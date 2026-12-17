package hyblock

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultUserAgent is sent with every request unless overridden.
const DefaultUserAgent = "hyblock-go/" + Version + " (+https://github.com/tigusigalpa/hyblock-go)"

const maxResponseBodyBytes = 32 << 20 // 32 MiB

// Client is the Hyblock Capital API client. It is safe for concurrent use by
// multiple goroutines.
type Client struct {
	apiKey        string
	baseURL       string
	httpClient    *http.Client
	timeout       time.Duration
	maxAttempts   int
	baseDelay     time.Duration
	maxRetryDelay time.Duration
	limiter       *tokenBucket
	logger        Logger
	userAgent     string
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient configures the HTTP client. The client value is copied so
// that applying WithTimeout does not mutate a caller-shared http.Client; the
// underlying transport and jar are still shared.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		if client != nil {
			clone := *client
			c.httpClient = &clone
		}
	}
}

// WithBaseURL overrides the API base URL. It is primarily useful for tests.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithTimeout changes the timeout of the configured HTTP client.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}

// WithRetry configures retry behavior for HTTP 429, 500, 502, 503, and 504.
// maxAttempts includes the initial request and is clamped to the documented
// maximum of 5 attempts; a value below 1 means one attempt.
func WithRetry(maxAttempts int, baseDelay time.Duration) Option {
	return func(c *Client) {
		if maxAttempts < 1 {
			maxAttempts = 1
		}
		if maxAttempts > DefaultMaxAttempts {
			maxAttempts = DefaultMaxAttempts
		}
		if baseDelay <= 0 {
			baseDelay = DefaultBaseDelay
		}
		c.maxAttempts = maxAttempts
		c.baseDelay = baseDelay
	}
}

// WithMaxRetryDelay caps exponential backoff delays.
func WithMaxRetryDelay(delay time.Duration) Option {
	return func(c *Client) {
		if delay > 0 {
			c.maxRetryDelay = delay
		}
	}
}

// WithRateLimit configures the client-side token-bucket limiter. Set rpm and
// burst according to the subscription plan. Non-positive rpm disables the
// limiter and is intended mainly for tests.
func WithRateLimit(rpm, burst int) Option {
	return func(c *Client) {
		if rpm <= 0 {
			c.limiter = nil
			return
		}
		c.limiter = newTokenBucket(rpm, burst)
	}
}

// WithLogger configures optional operational logging. The logger never
// receives the API key and must be safe for concurrent use. A nil logger
// restores the no-op logger.
func WithLogger(logger Logger) Option {
	return func(c *Client) {
		if logger == nil {
			c.logger = nopLogger{}
			return
		}
		c.logger = logger
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		if strings.TrimSpace(userAgent) != "" {
			c.userAgent = userAgent
		}
	}
}

// NewClient creates a Hyblock API client authenticated with apiKey. The key is
// sent in the x-api-key header on every request.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	c := &Client{
		apiKey:        apiKey,
		baseURL:       DefaultBaseURL,
		httpClient:    &http.Client{Timeout: DefaultTimeout},
		maxAttempts:   DefaultMaxAttempts,
		baseDelay:     DefaultBaseDelay,
		maxRetryDelay: DefaultMaxRetryDelay,
		logger:        nopLogger{},
		userAgent:     DefaultUserAgent,
	}
	c.limiter = newTokenBucket(DefaultRateLimitRPM, DefaultRateLimitBurst)
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	if c.timeout > 0 && c.httpClient != nil {
		c.httpClient.Timeout = c.timeout
	}
	u, err := url.Parse(c.baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("hyblock: invalid base URL %q", c.baseURL)
	}
	return c, nil
}

// NewClientFromEnv creates a client using the HYBLOCK_API_KEY environment
// variable.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	return NewClient(os.Getenv("HYBLOCK_API_KEY"), opts...)
}

type queryParams interface {
	Validate() error
	Values() url.Values
}

func validateAndValues(params queryParams) (url.Values, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	return params.Values(), nil
}

func retryableStatus(status int) bool {
	return status == 429 || status == 500 || status == 502 || status == 503 || status == 504
}

func parseRetryAfter(value string) (time.Duration, bool) {
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if at, err := http.ParseTime(value); err == nil {
		if delay := time.Until(at); delay > 0 {
			return delay, true
		}
		return 0, true
	}
	return 0, false
}

func (c *Client) backoffDelay(failedAttempt int, retryAfter string) time.Duration {
	if delay, ok := parseRetryAfter(retryAfter); ok {
		return delay
	}
	shift := failedAttempt - 1
	if shift < 0 {
		shift = 0
	}
	if shift > 20 {
		shift = 20
	}
	delay := c.baseDelay
	if delay <= 0 || delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	for i := 0; i < shift && delay < c.maxRetryDelay; i++ {
		if delay > c.maxRetryDelay/2 {
			delay = c.maxRetryDelay
			break
		}
		delay *= 2
	}
	if delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	// Jitter in [50%, 150%) prevents synchronized retry storms. The configured
	// maximum applies to the final jittered delay as well as the raw backoff.
	jitter := 0.5 + rand.Float64()
	delay = time.Duration(float64(delay) * jitter)
	if delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	return delay
}

func (c *Client) newRequest(ctx context.Context, path string, query url.Values) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("hyblock: build request URL: %w", err)
	}
	if len(query) != 0 {
		u.RawQuery = query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	return req, nil
}

// Do executes an authenticated GET request with the client's rate-limit and
// retry policy and returns a copy of the raw response body. It is intended for
// advanced use and forward compatibility; prefer the typed endpoint methods.
func (c *Client) Do(ctx context.Context, path string, query url.Values) ([]byte, error) {
	return c.do(ctx, path, query)
}

// do executes one logical GET request, including rate limiting and retries.
// It returns a fresh copy of the response body on success.
func (c *Client) do(ctx context.Context, path string, query url.Values) ([]byte, error) {
	if ctx == nil {
		return nil, fmt.Errorf("hyblock: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 1; attempt <= c.maxAttempts; attempt++ {
		if err := c.limiter.wait(ctx); err != nil {
			return nil, err
		}
		req, err := c.newRequest(ctx, path, query)
		if err != nil {
			return nil, err
		}
		c.logger.Debugf("hyblock request attempt=%d method=GET path=%s", attempt, path)
		resp, err := c.httpClient.Do(req)
		if err != nil {
			// The SDK intentionally retries only the documented response statuses,
			// not arbitrary transport errors.
			return nil, fmt.Errorf("hyblock: request failed: %w", err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes+1))
		closeErr := resp.Body.Close()
		if readErr != nil {
			return nil, fmt.Errorf("hyblock: read response: %w", readErr)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("hyblock: close response: %w", closeErr)
		}
		if len(body) > maxResponseBodyBytes {
			return nil, fmt.Errorf("hyblock: response body exceeds %d bytes", maxResponseBodyBytes)
		}

		if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
			c.logger.Debugf("hyblock response status=%d path=%s bytes=%d", resp.StatusCode, path, len(body))
			return append([]byte(nil), body...), nil
		}

		retryAfter := resp.Header.Get("Retry-After")
		lastErr = newAPIError(resp.StatusCode, body, retryAfter, attempt-1)
		if !retryableStatus(resp.StatusCode) || attempt == c.maxAttempts {
			return nil, lastErr
		}
		delay := c.backoffDelay(attempt, retryAfter)
		c.logger.Warnf("hyblock retrying path=%s status=%d attempt=%d delay=%s", path, resp.StatusCode, attempt+1, delay)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	body, err := c.do(ctx, path, query)
	if err != nil {
		return err
	}
	if out == nil || len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("hyblock: decode %s response: %w", path, err)
	}
	return nil
}

func (c *Client) getText(ctx context.Context, path string, query url.Values) (string, error) {
	body, err := c.do(ctx, path, query)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
