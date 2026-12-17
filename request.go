package hyblock

import (
	"net/url"
	"strconv"
	"strings"
)

var validLimits = map[int]struct{}{5: {}, 10: {}, 20: {}, 50: {}, 100: {}, 500: {}, 1000: {}}

func validateLimit(field string, limit *int) error {
	if limit == nil {
		return nil
	}
	if _, ok := validLimits[*limit]; !ok {
		return newParamError(field, "must be one of 5, 10, 20, 50, 100, 500, 1000")
	}
	return nil
}

func validateTimeRange(startTime, endTime *int64) error {
	if startTime != nil && *startTime < 0 {
		return newParamError("startTime", "must be a non-negative Unix timestamp in seconds")
	}
	if endTime != nil && *endTime < 0 {
		return newParamError("endTime", "must be a non-negative Unix timestamp in seconds")
	}
	if startTime != nil && endTime != nil && *startTime > *endTime {
		return newParamError("startTime", "must be less than or equal to endTime")
	}
	return nil
}

func validateUnixField(field string, value *int64) error {
	if value != nil && *value < 0 {
		return newParamError(field, "must be a non-negative Unix timestamp in seconds")
	}
	return nil
}

var allowedDepthNumbers = map[string]struct{}{
	"0": {}, "0.1": {}, "0.25": {}, "0.5": {}, "0.75": {},
	"1": {}, "2": {}, "5": {}, "10": {}, "20": {},
}

func validateDepthMode(depth *string, allowQuote, allowFull bool) error {
	if depth == nil || *depth == "" {
		return nil
	}
	parts := strings.Split(*depth, ",")
	if len(parts) > 2 {
		return newParamError("depth", "must contain at most two comma-separated depths")
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if _, ok := allowedDepthNumbers[part]; ok {
			continue
		}
		if part == "quote" && allowQuote && len(parts) == 1 {
			continue
		}
		if part == "full" && allowFull && len(parts) == 1 {
			continue
		}
		return newParamError("depth", "contains unsupported value %q", part)
	}
	if len(parts) == 2 {
		start, startErr := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		end, endErr := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if startErr == nil && endErr == nil && start > end {
			return newParamError("depth", "range start must be less than or equal to range end")
		}
	}
	return nil
}

func validateDepth(depth *string) error {
	// Compatibility validator used by tests and older generated code: allow the
	// broadest documented depth vocabulary.
	return validateDepthMode(depth, true, true)
}

func validateSort(sort *Sort) error {
	if sort != nil && !sort.Valid() {
		return newParamError("sort", "must be asc or desc")
	}
	return nil
}

func validateAdvanceFilter(filter *AdvanceFilter) error {
	if filter != nil && !filter.Valid() {
		return newParamError("advanceFilter", "must be none, normalize, anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

func validateEnumValue(field, value string, allowed ...string) error {
	for _, candidate := range allowed {
		if value == candidate {
			return nil
		}
	}
	return newParamError(field, "must be one of %s", strings.Join(allowed, ", "))
}

func validateOptionalEnum(field string, value *string, allowed ...string) error {
	if value == nil || *value == "" {
		return nil
	}
	return validateEnumValue(field, *value, allowed...)
}

func validateCSVEnum(field string, value *string, allowed ...string) error {
	if value == nil || *value == "" {
		return nil
	}
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, candidate := range allowed {
		allowedSet[candidate] = struct{}{}
	}
	for _, part := range strings.Split(*value, ",") {
		part = strings.TrimSpace(part)
		if _, ok := allowedSet[part]; !ok {
			return newParamError(field, "contains unsupported value %q; expected comma-separated values from %s", part, strings.Join(allowed, ", "))
		}
	}
	return nil
}

func validateIntegerStringRange(field string, value *string, min, max int) error {
	if value == nil || *value == "" {
		return nil
	}
	n, err := strconv.Atoi(*value)
	if err != nil || n < min || n > max {
		return newParamError(field, "must be an integer between %d and %d", min, max)
	}
	return nil
}

func validateBucket(bucket *string) error {
	if bucket == nil || *bucket == "" {
		return nil
	}
	if *bucket == "all" {
		return nil
	}
	seen := make(map[string]struct{})
	for _, part := range strings.Split(*bucket, ",") {
		part = strings.TrimSpace(part)
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > 7 {
			return newParamError("bucket", "must be all or comma-separated bucket numbers from 1 through 7")
		}
		if _, ok := seen[part]; ok {
			return newParamError("bucket", "contains duplicate bucket %q", part)
		}
		seen[part] = struct{}{}
	}
	return nil
}

func validateOIDV(value *string) error {
	if value == nil || *value == "" {
		return nil
	}
	parts := strings.Split(*value, ",")
	if len(parts) != 2 {
		return newParamError("oidv", "must contain exactly two comma-separated floats, for example -1,1")
	}
	for _, part := range parts {
		n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || n < -1 || n > 1 {
			return newParamError("oidv", "values must be floats between -1 and 1")
		}
	}
	return nil
}

func validateAdvanceFilterMode(filter *AdvanceFilter, allowAnchors bool) error {
	if filter == nil {
		return nil
	}
	if *filter == AdvanceFilterNone || *filter == AdvanceFilterNormalize {
		return nil
	}
	if allowAnchors && filter.IsAnchor() {
		return nil
	}
	if allowAnchors {
		return newParamError("advanceFilter", "must be none, normalize, anchor_1h, anchor_4h, or anchor_1d")
	}
	return newParamError("advanceFilter", "must be none or normalize for this endpoint")
}

func validateOHLCGraph(exchange *Exchange, ohlcGraph *string) error {
	if exchange == nil || ohlcGraph == nil || *ohlcGraph == "" {
		return nil
	}
	for _, candidate := range strings.Split(string(*exchange), ",") {
		if strings.TrimSpace(candidate) == *ohlcGraph {
			return nil
		}
	}
	return newParamError("ohlcgraph", "must be one of the exchanges in exchange")
}

func setString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setStringPtr(q url.Values, key string, value *string) {
	if value != nil && *value != "" {
		q.Set(key, *value)
	}
}

func setIntPtr(q url.Values, key string, value *int) {
	if value != nil {
		q.Set(key, strconv.Itoa(*value))
	}
}

func setInt64Ptr(q url.Values, key string, value *int64) {
	if value != nil {
		q.Set(key, strconv.FormatInt(*value, 10))
	}
}

func joinCSV(values []string) string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return strings.Join(out, ",")
}

// JoinExchanges joins exchange identifiers for endpoints that accept a
// comma-separated exchange list.
func JoinExchanges(exchanges ...Exchange) Exchange {
	values := make([]string, 0, len(exchanges))
	for _, exchange := range exchanges {
		values = append(values, string(exchange))
	}
	return Exchange(joinCSV(values))
}
