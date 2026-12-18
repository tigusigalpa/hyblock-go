package hyblock

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
)

// MaxPaginationIterations is the hard safety limit used by Pages and FetchAll
// to prevent infinite pagination loops.
const MaxPaginationIterations = 10000

// Pages iterates candle-based time-series data by repeatedly advancing
// startTime by one timeframe after the last timestamp. It requires strictly
// ascending, unique timestamps within the requested range. It is not suitable
// for snapshots with multiple records sharing a timestamp. The callback owns
// the page; returning false stops iteration without another request.
// values must include startTime, endTime, and timeframe. The helper forces
// ascending sort order and uses limit=1000 unless a limit is already present.
// Normalization is not supported because the API normalizes each request
// independently rather than across the entire history.
func Pages[T Timestamped](ctx context.Context, c *Client, path string, values url.Values, yield func([]T) bool) error {
	if c == nil {
		return fmt.Errorf("hyblock: nil client")
	}
	if yield == nil {
		return fmt.Errorf("hyblock: nil page callback")
	}
	q := make(url.Values, len(values))
	for key, vals := range values {
		q[key] = append([]string(nil), vals...)
	}
	start, err := strconv.ParseInt(q.Get("startTime"), 10, 64)
	if err != nil || start < 0 {
		return newParamError("startTime", "is required for pagination and must be Unix seconds")
	}
	end, err := strconv.ParseInt(q.Get("endTime"), 10, 64)
	if err != nil || end < start {
		return newParamError("endTime", "is required for pagination and must be greater than or equal to startTime")
	}
	timeframe := Timeframe(q.Get("timeframe"))
	step := int64(timeframe.Duration().Seconds())
	if step <= 0 {
		return newParamError("timeframe", "is required for pagination and must be a documented timeframe")
	}
	if q.Get("advanceFilter") == string(AdvanceFilterNormalize) {
		return newParamError("advanceFilter", "normalize is not supported for pagination; fetch raw data and normalize the complete series")
	}
	q.Set("sort", string(SortAsc))
	if q.Get("limit") == "" {
		q.Set("limit", "1000")
	}
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit <= 0 {
		return newParamError("limit", "must be a positive integer for pagination")
	}

	currentStart := start
	for iteration := 0; iteration < MaxPaginationIterations; iteration++ {
		var envelope Envelope[[]T]
		if err := c.getJSON(ctx, path, q, &envelope); err != nil {
			return err
		}
		page := envelope.Data
		if len(page) == 0 {
			return nil
		}
		// Check the server's ordering and bounds before passing the page to
		// the consumer. Otherwise a repeated, descending or out-of-range
		// page can cause gaps, duplicate candles or an infinite loop.
		var last int64
		for i, item := range page {
			// T can also be a pointer to a timestamped type. Reject null
			// elements before calling a method on a nil receiver.
			v := reflect.ValueOf(item)
			if !v.IsValid() || (v.Kind() == reflect.Ptr && v.IsNil()) {
				return fmt.Errorf("hyblock: pagination received a null item at index %d", i)
			}
			ts := item.UnixTimestamp()
			if ts < currentStart || ts > end || (i > 0 && ts <= last) {
				return fmt.Errorf("hyblock: pagination made no progress or received unordered/out-of-range timestamps at startTime %d (item %d: %d)", currentStart, i, ts)
			}
			last = ts
		}
		// Compute cursor state before calling user code. The consumer can
		// freely mutate or retain the page without changing pagination.
		// Subtraction avoids overflowing last+step near MaxInt64.
		done := end-last < step
		if !yield(page) {
			return nil
		}
		if done {
			return nil
		}
		// Do not assume a short page means end-of-history: the service can
		// return fewer rows than requested or apply a lower page-size cap.
		next := last + step
		currentStart = next
		q.Set("startTime", strconv.FormatInt(next, 10))
	}
	return fmt.Errorf("hyblock: pagination exceeded %d iterations", MaxPaginationIterations)
}

// FetchAll retrieves all available pages for a time-series endpoint and
// returns one concatenated slice. values must include startTime, endTime, and
// timeframe. At most MaxPaginationIterations page requests are made (each
// page may be retried according to the client's retry policy).
func FetchAll[T Timestamped](ctx context.Context, c *Client, path string, values url.Values) ([]T, error) {
	var out []T
	err := Pages(ctx, c, path, values, func(page []T) bool {
		out = append(out, page...)
		return true
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
