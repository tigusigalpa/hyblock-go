package hyblock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type memoryLogger struct {
	mu       sync.Mutex
	messages []string
}

func (l *memoryLogger) Debugf(format string, args ...any) { l.add(format, args...) }
func (l *memoryLogger) Infof(format string, args ...any)  { l.add(format, args...) }
func (l *memoryLogger) Warnf(format string, args ...any)  { l.add(format, args...) }

func (l *memoryLogger) add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.messages = append(l.messages, fmt.Sprintf(format, args...))
}

func (l *memoryLogger) joined() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.messages, "\n")
}

func newTestClient(t *testing.T, server *httptest.Server, opts ...Option) *Client {
	t.Helper()
	base := []Option{WithBaseURL(server.URL), WithRateLimit(0, 0), WithRetry(1, time.Millisecond)}
	client, err := NewClient("test-key", append(base, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestNewClientRequiresAPIKey(t *testing.T) {
	if _, err := NewClient(""); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
}

func TestWithTimeoutAppliesIndependentOfOptionOrder(t *testing.T) {
	custom := &http.Client{}
	client, err := NewClient("test-key", WithTimeout(123*time.Millisecond), WithHTTPClient(custom))
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Timeout != 123*time.Millisecond {
		t.Fatalf("timeout = %s", client.httpClient.Timeout)
	}
}

func TestOpenInterestHeadersQueryAndDecode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/openInterest" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q", got)
		}
		if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "hyblock-go/") {
			t.Errorf("User-Agent = %q", got)
		}
		q := r.URL.Query()
		for key, want := range map[string]string{
			"coin":        "BTC",
			"exchange":    "binance_perp_stable",
			"timeframe":   "1h",
			"limit":       "5",
			"startTime":   "1700000000",
			"endTime":     "1700003600",
			"sort":        "asc",
			"marketTypes": "all",
		} {
			if got := q.Get(key); got != want {
				t.Errorf("query %s = %q, want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"openDate":1700000000,"open":1,"high":2,"low":0.5,"close":1.5}],"metadata":{"exchanges":["binance_perp_stable"],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()

	client := newTestClient(t, server)
	resp, err := client.OpenInterest(context.Background(), OpenInterestParams{
		Coin:        "BTC",
		Exchange:    Ptr(Exchange("binance_perp_stable")),
		Timeframe:   Timeframe1h,
		Limit:       Ptr(5),
		StartTime:   Ptr(int64(1700000000)),
		EndTime:     Ptr(int64(1700003600)),
		Sort:        Ptr(SortAsc),
		MarketTypes: Ptr(MarketTypeAll),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("len(data) = %d", len(resp.Data))
	}
	candle := resp.Data[0]
	if candle.OpenDate.Unix() != 1700000000 || candle.Open != 1 || candle.High != 2 || candle.Low != 0.5 || candle.Close != 1.5 {
		t.Fatalf("unexpected candle: %+v", candle)
	}
	if got := candle.OpenDate.Time().Location(); got != time.UTC {
		t.Fatalf("OpenDate location = %v", got)
	}
	if len(resp.Metadata.Exchanges) != 1 {
		t.Fatalf("unexpected metadata: %+v", resp.Metadata)
	}
}

func TestAPIErrors(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantIs     []error
		wantCode   string
		wantPlan   string
		wantAPIErr bool
	}{
		{
			name:   "400 forbidden key",
			status: 400,
			body:   `{"message":"Forbidden"}`,
			wantIs: []error{ErrBadRequest, ErrUnauthorized},
		},
		{
			name:     "403 plan",
			status:   403,
			body:     `{"detail":{"error_code":"PLAN_LIMIT","message":"Advanced plan required for this endpoint"}}`,
			wantIs:   []error{ErrForbidden},
			wantCode: "PLAN_LIMIT",
			wantPlan: "Advanced",
		},
		{
			name:     "422 invalid input",
			status:   422,
			body:     `{"detail":{"error_code":"INVALID_INPUT","message":"unsupported coin exchange pair"}}`,
			wantIs:   []error{ErrInvalidInput},
			wantCode: "INVALID_INPUT",
		},
		{
			name:     "500 server",
			status:   500,
			body:     `{"detail":{"error_code":"INTERNAL","message":"boom"}}`,
			wantIs:   []error{ErrServerError},
			wantCode: "INTERNAL",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			client := newTestClient(t, server)
			_, err := client.Catalog(context.Background(), CatalogParams{})
			if err == nil {
				t.Fatal("expected error")
			}
			for _, want := range tt.wantIs {
				if !errors.Is(err, want) {
					t.Errorf("errors.Is(err, %v) = false; err=%v", want, err)
				}
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %T", err)
			}
			if apiErr.StatusCode != tt.status || apiErr.ErrorCode != tt.wantCode {
				t.Fatalf("unexpected APIError: %+v", apiErr)
			}
			if tt.wantPlan != "" {
				var planErr *PlanError
				if !errors.As(err, &planErr) {
					t.Fatalf("expected PlanError, got %T", err)
				}
				if planErr.RequiredPlan != tt.wantPlan {
					t.Fatalf("RequiredPlan = %q", planErr.RequiredPlan)
				}
			}
		})
	}
}

func TestRateLimitErrorAfterRetries(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail":{"error_code":"TOO_MANY_REQUEST","message":"slow down"}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server, WithRetry(3, time.Millisecond))
	_, err := client.Catalog(context.Background(), CatalogParams{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	var rateErr *RateLimitError
	if !errors.As(err, &rateErr) {
		t.Fatalf("expected RateLimitError, got %T", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.ErrorCode != "TOO_MANY_REQUEST" || apiErr.RetryAfter != "0" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestRetryableStatusesEventuallySucceed(t *testing.T) {
	for _, status := range []int{429, 500, 502, 503, 504} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if atomic.AddInt32(&calls, 1) == 1 {
					w.WriteHeader(status)
					_, _ = w.Write([]byte(`{"detail":{"error_code":"TEMPORARY","message":"temporary"}}`))
					return
				}
				_, _ = w.Write([]byte(`{"data":{}}`))
			}))
			defer server.Close()
			client := newTestClient(t, server, WithRetry(2, time.Millisecond))
			if _, err := client.Catalog(context.Background(), CatalogParams{}); err != nil {
				t.Fatal(err)
			}
			if got := atomic.LoadInt32(&calls); got != 2 {
				t.Fatalf("calls = %d, want 2", got)
			}
		})
	}
}

func TestNoRetryOnClientErrors(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 410, 422} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&calls, 1)
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"detail":{"error_code":"ERROR","message":"no retry"}}`))
			}))
			defer server.Close()
			client := newTestClient(t, server, WithRetry(5, time.Millisecond))
			_, err := client.Catalog(context.Background(), CatalogParams{})
			if err == nil {
				t.Fatal("expected error")
			}
			if got := atomic.LoadInt32(&calls); got != 1 {
				t.Fatalf("calls = %d, want 1", got)
			}
		})
	}
}

func TestCanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Catalog(ctx, CatalogParams{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestParamValidation(t *testing.T) {
	tests := []struct {
		name   string
		params OpenInterestParams
		field  string
	}{
		{"missing coin", OpenInterestParams{Timeframe: Timeframe1h}, "coin"},
		{"bad timeframe", OpenInterestParams{Coin: "BTC", Timeframe: Timeframe("30m")}, "timeframe"},
		{"bad limit", OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h, Limit: Ptr(7)}, "limit"},
		{"bad range", OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h, StartTime: Ptr(int64(20)), EndTime: Ptr(int64(10))}, "startTime"},
		{"bad sort", OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h, Sort: Ptr(Sort("up"))}, "sort"},
		{"bad advance filter", OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilter("bad"))}, "advanceFilter"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.params.Validate()
			var paramErr *ParamError
			if !errors.As(err, &paramErr) {
				t.Fatalf("expected ParamError, got %T %v", err, err)
			}
			if paramErr.Field != tt.field {
				t.Fatalf("field = %q, want %q", paramErr.Field, tt.field)
			}
		})
	}

	depthParams := BidAskParams{Coin: "BTC", Timeframe: Timeframe1h, Depth: Ptr("1,5,10")}
	if err := depthParams.Validate(); err == nil {
		t.Fatal("expected depth validation error")
	}
	for _, depth := range []string{"quote", "full", "0,5", "0.25,2"} {
		depthParams.Depth = Ptr(depth)
		if err := depthParams.Validate(); err != nil {
			t.Fatalf("expected depth %q to be valid for bidAsk: %v", depth, err)
		}
	}
	globalDepth := GlobalBidAskParams{Timeframe: Timeframe1h, Depth: Ptr("quote")}
	if err := globalDepth.Validate(); err == nil {
		t.Fatal("expected quote depth to be rejected for globalBidAsk")
	}
}

func TestNewClientRejectsInvalidBaseURL(t *testing.T) {
	for _, baseURL := range []string{"", "not-a-url", "ftp://example.com"} {
		if _, err := NewClient("key", WithBaseURL(baseURL)); err == nil {
			t.Fatalf("expected invalid base URL error for %q", baseURL)
		}
	}
}

func TestBackoffDelayCapsWithoutOverflow(t *testing.T) {
	client, err := NewClient("key", WithRetry(5, time.Hour), WithMaxRetryDelay(10*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 5; attempt++ {
		if got := client.backoffDelay(attempt, ""); got > 10*time.Second {
			t.Fatalf("attempt %d jittered delay %s exceeds configured cap", attempt, got)
		}
	}
}

func TestWithHTTPClientDoesNotMutateCallerClient(t *testing.T) {
	custom := &http.Client{}
	client, err := NewClient("key", WithHTTPClient(custom), WithTimeout(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if custom.Timeout != 0 {
		t.Fatalf("caller client timeout mutated to %s", custom.Timeout)
	}
	if client.httpClient.Timeout != 3*time.Second {
		t.Fatalf("client timeout = %s", client.httpClient.Timeout)
	}
}

func TestLoggerNeverReceivesAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"detail":{"error_code":"SERVICE_UNAVAILABLE","message":"unavailable"}}`))
	}))
	defer server.Close()
	logger := &memoryLogger{}
	client := newTestClient(t, server, WithLogger(logger), WithRetry(2, time.Millisecond))
	_, err := client.OpenInterest(context.Background(), OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h})
	if err == nil {
		t.Fatal("expected server error")
	}
	logs := logger.joined()
	if logs == "" {
		t.Fatal("expected logger output")
	}
	if strings.Contains(logs, "test-key") {
		t.Fatalf("logger output leaked API key: %s", logs)
	}
}

func TestDoReturnsRawResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[],"metadata":{"exchanges":[],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	body, err := client.Do(context.Background(), "/openInterest", url.Values{"coin": []string{"BTC"}})
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(body) {
		t.Fatalf("invalid JSON body: %s", body)
	}
}

func TestLiquidationHeatmapTypedDecoding(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"startingPrice":64000,"endingPrice":64100,"side":"long","size":123.5,"timestamp":1700000000}],"metadata":{"exchanges":["binance_perp_stable"],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	resp, err := client.LiquidationHeatmap(context.Background(), LiquidationHeatmapParams{Coin: "BTC", Lookback: Ptr("12h")})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Timestamp.Unix() != 1700000000 || resp.Data[0].Size != 123.5 {
		t.Fatalf("unexpected heatmap response: %+v", resp.Data)
	}
}

func TestJoinExchanges(t *testing.T) {
	joined := JoinExchanges("binance_perp_stable", "bybit_perp_stable")
	if joined != Exchange("binance_perp_stable,bybit_perp_stable") {
		t.Fatalf("joined exchanges = %q", joined)
	}
	params := OpenInterestParams{Coin: "BTC", Exchange: &joined, Timeframe: Timeframe1h}
	if err := params.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := params.Values().Get("exchange"); got != string(joined) {
		t.Fatalf("exchange query = %q", got)
	}
}

func TestEndpointSpecificAdvanceFilterValidation(t *testing.T) {
	// /liquidation documents only none/normalize, unlike most anchored-capable series.
	params := LiquidationParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)}
	if err := params.Validate(); err == nil {
		t.Fatal("expected anchor advanceFilter to be rejected for liquidation")
	}
	params.AdvanceFilter = Ptr(AdvanceFilterNormalize)
	if err := params.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSpecializedParameterValidation(t *testing.T) {
	if err := (LiquidationHeatmapParams{Coin: "BTC", Lookback: Ptr("12h"), Leverage: Ptr("L1"), Scaling: Ptr("relative")}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (LiquidationHeatmapParams{Coin: "BTC", Lookback: Ptr("30d")}).Validate(); err == nil {
		t.Fatal("expected invalid heatmap lookback error")
	}
	if err := (LiquidationLevelsTradingViewParams{Coin: "BTC", Exchange: "binance_perp_stable", Tier: Ptr("3"), OpenDuration: Ptr("99"), OIDV: Ptr("-1,1")}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (LiquidationLevelsTradingViewParams{Coin: "BTC", Exchange: "binance_perp_stable", Tier: Ptr("4")}).Validate(); err == nil {
		t.Fatal("expected invalid tier error")
	}
	if err := (LiquidationLevelsTradingViewParams{Coin: "BTC", Exchange: "binance_perp_stable", OIDV: Ptr("-2,1")}).Validate(); err == nil {
		t.Fatal("expected invalid oidv error")
	}
	if err := (ProfilesToolDataParams{Coin: "BTC", Exchange: "binance_perp_stable", ProfileType: "netLongs", Precision: Ptr("5")}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (ProfilesToolDataParams{Coin: "BTC", Exchange: "binance_perp_stable", ProfileType: "bad"}).Validate(); err == nil {
		t.Fatal("expected invalid profileType error")
	}
	if err := (LiquidationHeatmapParams{Coin: "BTC", Exchange: Ptr(Exchange("binance_perp_stable,bybit_perp_stable")), OHLCGraph: Ptr("okx_perp_stable")}).Validate(); err == nil {
		t.Fatal("expected ohlcgraph cross-field validation error")
	}
	if err := (CombinedBookParams{Coin: "BTC", Timeframe: Timeframe1h, Depth: Ptr("1,5")}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (CombinedBookParams{Coin: "BTC", Timeframe: Timeframe1h, Depth: Ptr("5,1")}).Validate(); err == nil {
		t.Fatal("expected descending depth range validation error")
	}
}

func TestAnchoredCompatibilityUsesReplacementEndpoint(t *testing.T) {
	var gotPath, gotFilter string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFilter = r.URL.Query().Get("advanceFilter")
		_, _ = w.Write([]byte(`{"data":[],"metadata":{"exchanges":[],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	_, err := client.AnchoredCVD(context.Background(), AnchoredCVDParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/volumeDelta" || gotFilter != "anchor_1d" {
		t.Fatalf("anchored compatibility request = path %q filter %q", gotPath, gotFilter)
	}
}

func TestAnchoredValidation(t *testing.T) {
	params := AnchoredCVDParams{Coin: "BTC", Timeframe: Timeframe1h}
	if err := params.Validate(); err == nil {
		t.Fatal("expected missing anchor error")
	}
	params.AdvanceFilter = Ptr(AdvanceFilterNormalize)
	if err := params.Validate(); err == nil {
		t.Fatal("expected non-anchor advanceFilter error")
	}
	params.AdvanceFilter = Ptr(AdvanceFilterAnchor1d)
	if err := params.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestUnixTimeJSON(t *testing.T) {
	var v UnixTime
	if err := json.Unmarshal([]byte(`1700000000`), &v); err != nil {
		t.Fatal(err)
	}
	if v.Unix() != 1700000000 {
		t.Fatalf("unix = %d", v.Unix())
	}
	if err := json.Unmarshal([]byte(`"1700000001"`), &v); err != nil {
		t.Fatal(err)
	}
	if v.Unix() != 1700000001 {
		t.Fatalf("unix = %d", v.Unix())
	}
	if err := json.Unmarshal([]byte(`null`), &v); err != nil {
		t.Fatal(err)
	}
	if v.Unix() != 0 {
		t.Fatalf("unix after null = %d", v.Unix())
	}
}

func TestFetchAllPagination(t *testing.T) {
	var starts []string
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := r.URL.Query().Get("startTime")
		mu.Lock()
		starts = append(starts, start)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if start == "1000" {
			_, _ = w.Write([]byte(`{"data":[{"openDate":1000,"open":1,"high":1,"low":1,"close":1},{"openDate":1060,"open":2,"high":2,"low":2,"close":2}]}`))
			return
		}
		if start == "1120" {
			_, _ = w.Write([]byte(`{"data":[{"openDate":1120,"open":3,"high":3,"low":3,"close":3}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	values := url.Values{}
	values.Set("startTime", "1000")
	values.Set("endTime", "1200")
	values.Set("timeframe", "1m")
	values.Set("limit", "2")
	items, err := FetchAll[Candle](context.Background(), client, "/openInterest", values)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d", len(items))
	}
	mu.Lock()
	gotStarts := append([]string(nil), starts...)
	mu.Unlock()
	if len(gotStarts) != 3 || gotStarts[0] != "1000" || gotStarts[1] != "1120" || gotStarts[2] != "1180" {
		t.Fatalf("starts = %v", gotStarts)
	}
}

func TestFetchAllDetectsNonProgressingPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"openDate":1000,"open":1,"high":1,"low":1,"close":1},{"openDate":1000,"open":1,"high":1,"low":1,"close":1}]}`))
	}))
	defer server.Close()
	client := newTestClient(t, server)
	values := url.Values{}
	values.Set("startTime", "1000")
	values.Set("endTime", "1200")
	values.Set("timeframe", "1m")
	values.Set("limit", "2")
	_, err := FetchAll[Candle](context.Background(), client, "/openInterest", values)
	if err == nil || !strings.Contains(err.Error(), "made no progress") {
		t.Fatalf("expected non-progressing pagination error, got %v", err)
	}
}

func TestFetchAllOpenInterestRequiresRange(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := newTestClient(t, server)
	_, err := client.FetchAllOpenInterest(context.Background(), OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h})
	if err == nil {
		t.Fatal("expected pagination validation error")
	}
	var paramErr *ParamError
	if !errors.As(err, &paramErr) {
		t.Fatalf("expected ParamError, got %T", err)
	}
}

func TestClientConcurrentUse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"metadata":{"exchanges":[],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()
	client := newTestClient(t, server, WithRateLimit(100000, 1000))
	var wg sync.WaitGroup
	errs := make(chan error, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := client.OpenInterest(context.Background(), OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}
