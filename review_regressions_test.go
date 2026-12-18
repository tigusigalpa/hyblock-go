package hyblock

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestAPIKeyNotForwardedAcrossOrigins(t *testing.T) {
	var calls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("x-api-key") != "" {
			t.Error("API key leaked to redirect destination")
		}
		fmt.Fprint(w, "success")
	}))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL+"/ping", http.StatusFound)
	}))
	defer source.Close()

	custom := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }}
	for _, opts := range [][]Option{nil, {WithHTTPClient(custom)}} {
		client := newTestClient(t, source, opts...)
		var apiErr *APIError
		if _, err := client.Ping(context.Background()); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusFound {
			t.Fatalf("expected blocked redirect as HTTP 302, got %v", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("redirect destination was contacted")
	}
}

func TestSameOriginRedirectAndCustomPolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ping" {
			http.Redirect(w, r, "/health", http.StatusMovedPermanently)
			return
		}
		if r.Header.Get("x-api-key") != "test-key" {
			t.Error("missing key on same-origin redirect")
		}
		fmt.Fprint(w, "success")
	}))
	defer server.Close()
	if got, err := newTestClient(t, server).Ping(context.Background()); err != nil || got != "success" {
		t.Fatalf("same-origin redirect: %q, %v", got, err)
	}
	customErr := errors.New("stop redirect")
	custom := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return customErr }}
	if _, err := newTestClient(t, server, WithHTTPClient(custom)).Ping(context.Background()); !errors.Is(err, customErr) {
		t.Fatalf("custom redirect policy not honored: %v", err)
	}
}

func TestClientBaseURLAndCustomTimeout(t *testing.T) {
	for _, raw := range []string{"https://example.com/v2?key=x", "https://example.com/v2?", "https://example.com/v2#fragment", "https://user:pass@example.com/v2", "http://:8080"} {
		if _, err := NewClient("key", WithBaseURL(raw)); err == nil {
			t.Errorf("accepted ambiguous base URL %q", raw)
		}
	}
	for _, timeout := range []time.Duration{0, time.Second} {
		custom := &http.Client{Timeout: timeout}
		client, err := NewClient("key", WithHTTPClient(custom))
		if err != nil {
			t.Fatal(err)
		}
		want := timeout
		if want == 0 {
			want = DefaultTimeout
		}
		if client.httpClient.Timeout != want || custom.Timeout != timeout {
			t.Fatalf("timeout: SDK=%s custom=%s, want SDK=%s custom=%s", client.httpClient.Timeout, custom.Timeout, want, timeout)
		}
	}
}

func TestRetryAfterOverflowAndCancellation(t *testing.T) {
	for _, header := range []string{"9223372036854775807", "99999999999999999999999999999999"} {
		if delay, ok := parseRetryAfter(header); !ok || delay != time.Duration(math.MaxInt64) {
			t.Errorf("parseRetryAfter(%q) = %s, %v", header, delay, ok)
		}
	}
	if delay, ok := parseRetryAfter(" 2 "); !ok || delay != 2*time.Second {
		t.Fatalf("valid retry header: %v, %v", delay, ok)
	}
	if delay, ok := parseRetryAfter(time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)); !ok || delay < 59*time.Minute || delay > time.Hour {
		t.Fatalf("HTTP date: %v, %v", delay, ok)
	}
	client, err := NewClient("key", WithRetry(5, time.Duration(math.MaxInt64)), WithMaxRetryDelay(time.Duration(math.MaxInt64)))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		if got := client.backoffDelay(5, ""); got < 0 {
			t.Fatalf("backoff overflow: %v", got)
		}
	}
	requested := make(chan struct{})
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(requested)
		}
		w.Header().Set("Retry-After", "99999999999999999999999999999999")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"detail":{"error_code":"TOO_MANY_REQUEST","message":"slow down"}}`)
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-requested
		cancel()
	}()
	if _, err := newTestClient(t, server, WithRetry(5, time.Millisecond)).Ping(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("unexpected retry after cancellation: %d attempts", calls.Load())
	}
}

func TestCanceledRateLimiterDoesNotConsumeToken(t *testing.T) {
	bucket := newTokenBucket(30, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := bucket.wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("wait with canceled context: %v", err)
	}
	if bucket.tokens != 1 {
		t.Fatalf("canceled request consumed a token: %v", bucket.tokens)
	}
}

func TestJSONResponsesMustContainData(t *testing.T) {
	for _, body := range []string{"", " ", "null", "{}", `{"data":null}`, `{"detail":{"error_code":"INVALID_INPUT"}}`, "[]", "not-json"} {
		t.Run(strconv.Quote(body), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer server.Close()
			client := newTestClient(t, server)
			if resp, err := client.OpenInterest(context.Background(), OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1m}); err == nil || resp != nil {
				t.Fatalf("invalid response accepted: %+v, %v", resp, err)
			}
		})
	}
}

func TestRawDoDoesNotLogQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "success")
	}))
	defer server.Close()
	logger := &memoryLogger{}
	client := newTestClient(t, server, WithLogger(logger))
	if _, err := client.Do(context.Background(), "/ping?key=test-key", nil); err != nil {
		t.Fatal(err)
	}
	if logs := logger.joined(); strings.Contains(logs, "test-key") {
		t.Fatalf("query contents in log: %s", logs)
	}
}

func paginationValues(start, end int64) url.Values {
	return url.Values{
		"startTime": {strconv.FormatInt(start, 10)},
		"endTime":   {strconv.FormatInt(end, 10)},
		"timeframe": {"1m"},
		"limit":     {"5"},
	}
}

func TestPagesCallbackCannotAlterCursor(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			fmt.Fprint(w, `{"data":[{"openDate":1000}]}`)
		case 2:
			if got := r.URL.Query().Get("startTime"); got != "1060" {
				t.Errorf("cursor = %s, want 1060", got)
			}
			fmt.Fprint(w, `{"data":[{"openDate":1060}]}`)
		default:
			t.Error("unexpected extra request")
			fmt.Fprint(w, `{"data":[]}`)
		}
	}))
	defer server.Close()
	q := paginationValues(1000, 1060)
	q.Set("sort", "desc")
	err := Pages(context.Background(), newTestClient(t, server), "/openInterest", q, func(page []Candle) bool {
		page[0].OpenDate = 99999
		return true
	})
	if err != nil || requests.Load() != 2 || q.Get("sort") != "desc" || q.Get("startTime") != "1000" {
		t.Fatalf("pagination: requests=%d query=%v err=%v", requests.Load(), q, err)
	}
}

func TestPaginationRejectsBadPageBeforeCallback(t *testing.T) {
	for _, body := range []string{
		`{"data":[{"openDate":1060},{"openDate":1000}]}`,
		`{"data":[{"openDate":1000},{"openDate":1000}]}`,
		`{"data":[{"openDate":999}]}`,
		`{"data":[{"openDate":1201}]}`,
		`{"data":[null]}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer server.Close()
			err := Pages(context.Background(), newTestClient(t, server), "/openInterest", paginationValues(1000, 1200), func([]*Candle) bool {
				t.Error("malformed page delivered to callback")
				return false
			})
			if err == nil {
				t.Fatal("expected pagination error")
			}
		})
	}
}

func TestPaginationOverflowAndNormalize(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprintf(w, `{"data":[{"openDate":%d}]}`, int64(math.MaxInt64-1))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	q := paginationValues(math.MaxInt64-1, math.MaxInt64)
	items, err := FetchAll[Candle](context.Background(), client, "/openInterest", q)
	if err != nil || len(items) != 1 || requests.Load() != 1 {
		t.Fatalf("unexpected result for final timestamp: %v, %v (requests=%d)", items, err, requests.Load())
	}
	q.Set("advanceFilter", "normalize")
	if _, err := FetchAll[Candle](context.Background(), client, "/openInterest", q); err == nil || requests.Load() != 1 {
		t.Fatalf("normalization accepted for multiple pages: %v (requests=%d)", err, requests.Load())
	}
}

func TestInvalidOIDVAndBuckets(t *testing.T) {
	for _, value := range []string{"NaN,1", "-1,NaN", "01,1", "1,1"} {
		if strings.Contains(value, "NaN") {
			if err := validateOIDV(&value); err == nil {
				t.Errorf("invalid oidv accepted: %s", value)
			}
		} else if err := validateBucket(&value); err == nil {
			t.Errorf("invalid bucket accepted: %s", value)
		}
	}
}

func TestRequiredPlanDoesNotConfuseCurrentPlan(t *testing.T) {
	for _, tc := range []struct{ message, want string }{
		{"Free plan cannot access this endpoint; upgrade to the Professional plan", "Professional"},
		{"Advanced plan required for this endpoint", "Advanced"},
		{"Free or Advanced", ""},
		{"endpoint unavailable", ""},
	} {
		if got := detectRequiredPlan(tc.message); got != tc.want {
			t.Errorf("detectRequiredPlan(%q) = %q, want %q", tc.message, got, tc.want)
		}
	}
	if err := (OpenInterestParams{}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("local validation does not match ErrInvalidInput: %v", err)
	}
}
