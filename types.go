package hyblock

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Version is the semantic version of this SDK.
const Version = "0.1.0"

// DefaultBaseURL is the Hyblock Capital API v2 base URL.
const DefaultBaseURL = "https://api.hyblockcapital.com/v2"

// DefaultTimeout is the default HTTP timeout.
const DefaultTimeout = 30 * time.Second

// DefaultMaxAttempts is the default maximum number of HTTP attempts,
// including the initial request.
const DefaultMaxAttempts = 5

// DefaultBaseDelay is the default initial retry backoff delay.
const DefaultBaseDelay = 500 * time.Millisecond

// DefaultMaxRetryDelay is the default maximum retry backoff delay.
const DefaultMaxRetryDelay = 10 * time.Second

// DefaultRateLimitRPM is the default client-side rate limit. It matches the
// Professional plan; use WithRateLimit to configure the Free or Advanced plan.
const DefaultRateLimitRPM = 600

// DefaultRateLimitBurst is the default client-side burst allowance. It
// matches the Professional plan.
const DefaultRateLimitBurst = 20

// Rate-limit constants for the public Hyblock subscription plans.
const (
	FreeRateLimitRPM           = 30
	FreeRateLimitBurst         = 1
	AdvancedRateLimitRPM       = 150
	AdvancedRateLimitBurst     = 3
	ProfessionalRateLimitRPM   = 600
	ProfessionalRateLimitBurst = 20
)

// Coin is a Hyblock coin symbol such as BTC or ETH.
type Coin string

// Exchange is a Hyblock exchange identifier such as binance_perp_stable.
// Some endpoints accept a comma-separated list of exchanges.
type Exchange string

// MarketType is a market-type filter. The exact allowed values depend on the
// endpoint; the constants below cover the values documented by Hyblock.
type MarketType string

// Market-type values documented by Hyblock endpoints. The documentation is
// not consistent across endpoint groups: most global endpoints use perp_coin,
// while some funding/open-interest pages use the per_coin spelling.
const (
	MarketTypeAll        MarketType = "all"
	MarketTypeSpot       MarketType = "spot"
	MarketTypePerpetuals MarketType = "perpetuals"
	MarketTypePerpStable MarketType = "perp_stable"
	MarketTypePerpCoin   MarketType = "perp_coin"
	MarketTypePerCoin    MarketType = "per_coin"
)

// Timeframe is a candle/aggregation timeframe.
type Timeframe string

// Timeframes documented for Hyblock time-series endpoints. The current
// OpenAPI pages consistently document these six values; contrary to some
// older third-party examples, 30m and 12h are not listed.
const (
	Timeframe1m  Timeframe = "1m"
	Timeframe5m  Timeframe = "5m"
	Timeframe15m Timeframe = "15m"
	Timeframe1h  Timeframe = "1h"
	Timeframe4h  Timeframe = "4h"
	Timeframe1d  Timeframe = "1d"
)

// Valid reports whether t is one of the documented timeframes.
func (t Timeframe) Valid() bool {
	switch t {
	case Timeframe1m, Timeframe5m, Timeframe15m, Timeframe1h, Timeframe4h, Timeframe1d:
		return true
	default:
		return false
	}
}

// Duration returns the duration represented by t. It returns zero for an
// unknown timeframe.
func (t Timeframe) Duration() time.Duration {
	switch t {
	case Timeframe1m:
		return time.Minute
	case Timeframe5m:
		return 5 * time.Minute
	case Timeframe15m:
		return 15 * time.Minute
	case Timeframe1h:
		return time.Hour
	case Timeframe4h:
		return 4 * time.Hour
	case Timeframe1d:
		return 24 * time.Hour
	default:
		return 0
	}
}

// Sort is the result ordering used by time-series endpoints.
type Sort string

// Sort values.
const (
	SortAsc  Sort = "asc"
	SortDesc Sort = "desc"
)

// Valid reports whether s is a documented sort value.
func (s Sort) Valid() bool { return s == SortAsc || s == SortDesc }

// AdvanceFilter is a server-side transformation/filter. The normalize value
// scales a series to a 0-100 range; anchor values compute anchored variants.
type AdvanceFilter string

// Advance-filter values documented by Hyblock.
const (
	AdvanceFilterNone      AdvanceFilter = "none"
	AdvanceFilterNormalize AdvanceFilter = "normalize"
	AdvanceFilterAnchor1h  AdvanceFilter = "anchor_1h"
	AdvanceFilterAnchor4h  AdvanceFilter = "anchor_4h"
	AdvanceFilterAnchor1d  AdvanceFilter = "anchor_1d"
)

// Valid reports whether f is a documented advance-filter value.
func (f AdvanceFilter) Valid() bool {
	switch f {
	case AdvanceFilterNone, AdvanceFilterNormalize, AdvanceFilterAnchor1h, AdvanceFilterAnchor4h, AdvanceFilterAnchor1d:
		return true
	default:
		return false
	}
}

// IsAnchor reports whether f is one of the anchored advance filters.
func (f AdvanceFilter) IsAnchor() bool {
	return f == AdvanceFilterAnchor1h || f == AdvanceFilterAnchor4h || f == AdvanceFilterAnchor1d
}

// Normalize is retained as a convenience vocabulary type for callers that
// think in terms of normalization rather than advance filters. Convert it to
// AdvanceFilter when populating request parameters.
type Normalize string

// Normalization modes. Normalize100 corresponds to AdvanceFilterNormalize.
const (
	NormalizeNone Normalize = "none"
	Normalize100  Normalize = "normalize"
)

// AdvanceFilter converts a normalization mode to the API's advanceFilter
// representation.
func (n Normalize) AdvanceFilter() AdvanceFilter { return AdvanceFilter(n) }

// UnixTime is a Unix timestamp in seconds as used by the Hyblock API.
type UnixTime int64

// Unix returns the timestamp as Unix seconds.
func (t UnixTime) Unix() int64 { return int64(t) }

// Time converts the timestamp to a UTC time.Time.
func (t UnixTime) Time() time.Time { return time.Unix(int64(t), 0).UTC() }

// String returns the UTC RFC3339 representation of the timestamp.
func (t UnixTime) String() string { return t.Time().Format(time.RFC3339) }

// MarshalJSON implements json.Marshaler.
func (t UnixTime) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(int64(t), 10)), nil
}

// UnmarshalJSON implements json.Unmarshaler. It accepts either a JSON number
// or a decimal string containing Unix seconds.
func (t *UnixTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = 0
		return nil
	}
	var n int64
	if err := json.Unmarshal(data, &n); err == nil {
		*t = UnixTime(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("hyblock: UnixTime must be a number or numeric string: %w", err)
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("hyblock: invalid UnixTime %q: %w", s, err)
	}
	*t = UnixTime(n)
	return nil
}

// UnixSeconds returns a pointer to the Unix-second representation of t. It is
// useful for optional startTime, endTime, and timestamp parameters.
func UnixSeconds(t time.Time) *int64 {
	v := t.Unix()
	return &v
}

// Ptr returns a pointer to v. It is useful for optional request parameters.
func Ptr[T any](v T) *T { return &v }

// Timestamped is implemented by response items that expose their primary Unix
// timestamp. It is used by the generic pagination helpers.
type Timestamped interface {
	UnixTimestamp() int64
}

// Candle is the common open/high/low/close shape returned by several Hyblock
// endpoints. OpenDate is a Unix timestamp in seconds.
type Candle struct {
	OpenDate UnixTime `json:"openDate"`
	Open     float64  `json:"open"`
	High     float64  `json:"high"`
	Low      float64  `json:"low"`
	Close    float64  `json:"close"`
}

// UnixTimestamp returns the candle open time as Unix seconds.
func (c Candle) UnixTimestamp() int64 { return c.OpenDate.Unix() }

// Metadata describes which requested exchanges were used or unsupported.
type Metadata struct {
	Exchanges            []string `json:"exchanges"`
	UnsupportedExchanges []string `json:"unsupportedExchanges"`
}

// Envelope is the common response envelope used by most Hyblock endpoints.
// Public endpoint methods return concrete response types rather than this
// generic type; it is exported for advanced custom decoding and pagination.
type Envelope[T any] struct {
	Data     T        `json:"data"`
	Metadata Metadata `json:"metadata"`
}

// RawResponse is used for endpoints whose current OpenAPI schema is empty or
// decommissioned. Data contains the raw JSON value of the data field.
type RawResponse struct {
	Data     json.RawMessage `json:"data"`
	Metadata Metadata        `json:"metadata"`
}

// Logger is the minimal structured-logging interface accepted by WithLogger.
// Implementations must be safe for concurrent use.
type Logger interface {
	Debugf(format string, args ...any)
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
}

type nopLogger struct{}

func (nopLogger) Debugf(string, ...any) {}
func (nopLogger) Infof(string, ...any)  {}
func (nopLogger) Warnf(string, ...any)  {}
