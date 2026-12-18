package hyblock

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// TestEndpointErrorMatrix exercises every public endpoint method against the
// API error classes documented by Hyblock. The endpoint coverage test covers
// the 200 response shape; this matrix covers client-visible error behavior.
func TestEndpointErrorMatrix(t *testing.T) {
	contracts := loadEndpointContracts(t)
	wantMethods := make(map[string]bool, len(contracts))
	for _, contract := range contracts {
		wantMethods[contract.Method] = true
	}
	scenarios := []struct {
		name             string
		status           int
		body             string
		retryAfter       string
		expectedAttempts int
		check            func(error) bool
	}{
		{
			name:             "bad request invalid input",
			status:           http.StatusBadRequest,
			body:             `{"detail":{"error_code":"INVALID_INPUT","message":"unsupported coin/exchange combination"}}`,
			expectedAttempts: 1,
			check: func(err error) bool {
				var apiErr *APIError
				return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusBadRequest && apiErr.ErrorCode == "INVALID_INPUT"
			},
		},
		{
			name:             "plan forbidden",
			status:           http.StatusForbidden,
			body:             `{"detail":{"error_code":"FORBIDDEN","message":"This endpoint requires the Professional plan"}}`,
			expectedAttempts: 1,
			check: func(err error) bool {
				var planErr *PlanError
				return errors.As(err, &planErr) && planErr.APIError != nil && planErr.APIError.StatusCode == http.StatusForbidden && planErr.RequiredPlan == "Professional"
			},
		},
		{
			name:             "rate limited with retry after",
			status:           http.StatusTooManyRequests,
			body:             `{"detail":{"error_code":"TOO_MANY_REQUEST","message":"too many requests"}}`,
			retryAfter:       "0",
			expectedAttempts: 2,
			check: func(err error) bool {
				var rateErr *RateLimitError
				return errors.As(err, &rateErr) && rateErr.APIError != nil && rateErr.APIError.StatusCode == http.StatusTooManyRequests && rateErr.APIError.ErrorCode == "TOO_MANY_REQUEST"
			},
		},
		{
			name:             "server error",
			status:           http.StatusServiceUnavailable,
			body:             `{"detail":{"error_code":"SERVICE_UNAVAILABLE","message":"upstream unavailable"}}`,
			expectedAttempts: 2,
			check: func(err error) bool {
				var apiErr *APIError
				return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusServiceUnavailable && apiErr.ErrorCode == "SERVICE_UNAVAILABLE"
			},
		},
	}

	for _, scenario := range scenarios {
		scenario := scenario
		t.Run(scenario.name, func(t *testing.T) {
			var requests atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if scenario.retryAfter != "" {
					w.Header().Set("Retry-After", scenario.retryAfter)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(scenario.status)
				_, _ = w.Write([]byte(scenario.body))
			}))
			defer server.Close()

			client, err := NewClient("test-key", WithBaseURL(server.URL), WithRateLimit(0, 0), WithRetry(2, time.Millisecond))
			if err != nil {
				t.Fatal(err)
			}
			calls := endpointTestCalls(client, context.Background())
			seen := make(map[string]bool, len(calls))
			for _, endpoint := range calls {
				if !wantMethods[endpoint.name] || seen[endpoint.name] {
					t.Fatalf("unexpected or repeated endpoint test: %s", endpoint.name)
				}
				seen[endpoint.name] = true
				endpoint := endpoint
				t.Run(endpoint.name, func(t *testing.T) {
					err := endpoint.call()
					if err == nil {
						t.Fatal("expected endpoint error")
					}
					if !scenario.check(err) {
						t.Fatalf("unexpected error type/value: %T: %v", err, err)
					}
				})
			}
			for name := range wantMethods {
				if !seen[name] {
					t.Errorf("missing error-matrix test for %s", name)
				}
			}
			wantRequests := int64(len(calls) * scenario.expectedAttempts)
			if got := requests.Load(); got != wantRequests {
				t.Fatalf("request attempts = %d, want %d", got, wantRequests)
			}
		})
	}
}
