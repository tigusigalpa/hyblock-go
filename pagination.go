package hyblock

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// MaxPaginationIterations is the hard safety limit used by Pages and FetchAll
// to prevent infinite pagination loops.
const MaxPaginationIterations = 10000

// Pages iterates time-series data by repeatedly advancing startTime. The
// callback receives a freshly copied page; returning false stops iteration.
// values must include startTime, endTime, and timeframe. The helper forces
// ascending sort order and uses limit=1000 unless a limit is already present.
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
		page := append([]T(nil), envelope.Data...)
		if len(page) == 0 {
			return nil
		}
		if !yield(page) {
			return nil
		}
		if len(page) < limit {
			return nil
		}
		next := page[len(page)-1].UnixTimestamp() + step
		if next > end {
			return nil
		}
		if next <= currentStart {
			return fmt.Errorf("hyblock: pagination made no progress at startTime %d", currentStart)
		}
		currentStart = next
		q.Set("startTime", strconv.FormatInt(next, 10))
	}
	return fmt.Errorf("hyblock: pagination exceeded %d iterations", MaxPaginationIterations)
}

// FetchAll retrieves all available pages for a time-series endpoint and
// returns one concatenated slice. values must include startTime, endTime, and
// timeframe. At most MaxPaginationIterations requests are made.
func FetchAll[T Timestamped](ctx context.Context, c *Client, path string, values url.Values) ([]T, error) {
	var out []T
	err := Pages(ctx, c, path, values, func(page []T) bool {
		out = append(out, page...)
		return true
	})
	if err != nil {
		return nil, err
	}
	return append([]T(nil), out...), nil
}
