// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "net/url"

// AnchoredCLSParams contains query parameters for AnchoredCLS.
type AnchoredCLSParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredCLSParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredCLSParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredCLSDParams contains query parameters for AnchoredCLSD.
type AnchoredCLSDParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredCLSDParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredCLSDParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredCVDParams contains query parameters for AnchoredCVD.
type AnchoredCVDParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredCVDParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredCVDParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// AnchoredGlobalAccountsParams contains query parameters for AnchoredGlobalAccounts.
type AnchoredGlobalAccountsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredGlobalAccountsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredGlobalAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredLiquidationLevelsCountParams contains query parameters for AnchoredLiquidationLevelsCount.
type AnchoredLiquidationLevelsCountParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredLiquidationLevelsCountParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredLiquidationLevelsCountParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredLiquidationLevelsSizeParams contains query parameters for AnchoredLiquidationLevelsSize.
type AnchoredLiquidationLevelsSizeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredLiquidationLevelsSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredLiquidationLevelsSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredOIDeltaParams contains query parameters for AnchoredOIDelta.
type AnchoredOIDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredOIDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredOIDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredTopTraderAccountsParams contains query parameters for AnchoredTopTraderAccounts.
type AnchoredTopTraderAccountsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredTopTraderAccountsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredTopTraderAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredTopTraderPositionsParams contains query parameters for AnchoredTopTraderPositions.
type AnchoredTopTraderPositionsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredTopTraderPositionsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredTopTraderPositionsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AnchoredWhaleRetailDeltaParams contains query parameters for AnchoredWhaleRetailDelta.
type AnchoredWhaleRetailDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AnchoredWhaleRetailDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	if p.AdvanceFilter == nil || !p.AdvanceFilter.IsAnchor() {
		return newParamError("advanceFilter", "is required for deprecated anchored compatibility methods and must be anchor_1h, anchor_4h, or anchor_1d")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AnchoredWhaleRetailDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// AsksIncreaseDecreaseParams contains query parameters for AsksIncreaseDecrease.
type AsksIncreaseDecreaseParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p AsksIncreaseDecreaseParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p AsksIncreaseDecreaseParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BestBidAskParams contains query parameters for BestBidAsk.
type BestBidAskParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BestBidAskParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BestBidAskParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	return q
}

// BidAskParams contains query parameters for BidAsk.
type BidAskParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidAskParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidAskParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BidAskDeltaParams contains query parameters for BidAskDelta.
type BidAskDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidAskDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidAskDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BidAskRatioParams contains query parameters for BidAskRatio.
type BidAskRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidAskRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidAskRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BidAskRatioDiffParams contains query parameters for BidAskRatioDiff.
type BidAskRatioDiffParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidAskRatioDiffParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidAskRatioDiffParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BidsAskSpreadParams contains query parameters for BidsAskSpread.
type BidsAskSpreadParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidsAskSpreadParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidsAskSpreadParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	return q
}

// BidsIncreaseDecreaseParams contains query parameters for BidsIncreaseDecrease.
type BidsIncreaseDecreaseParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BidsIncreaseDecreaseParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BidsIncreaseDecreaseParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// BotTrackerParams contains query parameters for BotTracker.
type BotTrackerParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BotTrackerParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BotTrackerParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// BuySellTradeCountRatioParams contains query parameters for BuySellTradeCountRatio.
type BuySellTradeCountRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BuySellTradeCountRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BuySellTradeCountRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// BuyVolumeParams contains query parameters for BuyVolume.
type BuyVolumeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BuyVolumeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BuyVolumeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// BvolParams contains query parameters for Bvol.
type BvolParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p BvolParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p BvolParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// CatalogParams contains query parameters for Catalog.
type CatalogParams struct {
	// Please enter valid endpoint name.
	EndpointName *string `json:"-"`
	// Please enter valid exchange name.
	Exchange *Exchange `json:"-"`
	// Please enter valid symbol.
	Symbol *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p CatalogParams) Validate() error {
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p CatalogParams) Values() url.Values {
	q := make(url.Values)
	if p.EndpointName != nil {
		q.Set("endpointName", string(*p.EndpointName))
	}
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	if p.Symbol != nil {
		q.Set("symbol", string(*p.Symbol))
	}
	return q
}

// CombinedBookParams contains query parameters for CombinedBook.
type CombinedBookParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p CombinedBookParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p CombinedBookParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	return q
}

// CumulativeLiqLevelParams contains query parameters for CumulativeLiqLevel.
type CumulativeLiqLevelParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// The leverage level(s) for the liquidation levels.
	Leverage *string `json:"-"`
	// Please enter the valid timestamp.
	Timestamp *int64 `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p CumulativeLiqLevelParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if err := validateCSVEnum("leverage", p.Leverage, "all", "low", "medium", "high"); err != nil {
		return err
	}
	if err := validateUnixField("timestamp", p.Timestamp); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p CumulativeLiqLevelParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	if p.Leverage != nil {
		q.Set("leverage", string(*p.Leverage))
	}
	setInt64Ptr(q, "timestamp", p.Timestamp)
	return q
}

// DataAvailabilityParams contains query parameters for DataAvailability.
type DataAvailabilityParams struct {
	// Please enter the valid coin.
	EndpointName string `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid coin.
	Coin *Coin `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p DataAvailabilityParams) Validate() error {
	if isBlank(p.EndpointName) {
		return newParamError("endpointName", "is required")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p DataAvailabilityParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "endpointName", string(p.EndpointName))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	if p.Coin != nil {
		q.Set("coin", string(*p.Coin))
	}
	return q
}

// DvolParams contains query parameters for Dvol.
type DvolParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p DvolParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p DvolParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// EndpointInfoParams contains query parameters for EndpointInfo.
type EndpointInfoParams struct {
	// Registered endpoint name.
	EndpointName string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p EndpointInfoParams) Validate() error {
	if isBlank(p.EndpointName) {
		return newParamError("endpointName", "is required")
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p EndpointInfoParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "endpointName", string(p.EndpointName))
	return q
}

// ExchangePremiumParams contains query parameters for ExchangePremium.
type ExchangePremiumParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Enter a valid single exchange for exchange1.
	Exchange1 string `json:"-"`
	// Enter a valid single exchange for exchange2.
	Exchange2 string `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter valid mode, Available values(percentage, standard).
	Mode *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p ExchangePremiumParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange1) {
		return newParamError("exchange1", "is required")
	}
	if isBlank(p.Exchange2) {
		return newParamError("exchange2", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateOptionalEnum("mode", p.Mode, "percentage", "standard"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p ExchangePremiumParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange1", string(p.Exchange1))
	setString(q, "exchange2", string(p.Exchange2))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Mode != nil {
		q.Set("mode", string(*p.Mode))
	}
	return q
}

// FearAndGreedIndexParams contains query parameters for FearAndGreedIndex.
type FearAndGreedIndexParams struct {
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p FearAndGreedIndexParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p FearAndGreedIndexParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// FundingRateParams contains query parameters for FundingRate.
type FundingRateParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid aggregationType, Available values: (sum, average) Default: sum.
	AggregationType *string `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p FundingRateParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateOptionalEnum("aggregationType", p.AggregationType, "sum", "average"); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p FundingRateParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AggregationType != nil {
		q.Set("aggregationType", string(*p.AggregationType))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// GlobalAccountsParams contains query parameters for GlobalAccounts.
type GlobalAccountsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalAccountsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// GlobalAsksIncreaseDecreaseParams contains query parameters for GlobalAsksIncreaseDecrease.
type GlobalAsksIncreaseDecreaseParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalAsksIncreaseDecreaseParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalAsksIncreaseDecreaseParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBidAskParams contains query parameters for GlobalBidAsk.
type GlobalBidAskParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBidAskParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBidAskParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBidAskDeltaParams contains query parameters for GlobalBidAskDelta.
type GlobalBidAskDeltaParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBidAskDeltaParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBidAskDeltaParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBidAskRatioParams contains query parameters for GlobalBidAskRatio.
type GlobalBidAskRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBidAskRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBidAskRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBidAskRatioIncreaseDecreaseParams contains query parameters for GlobalBidAskRatioIncreaseDecrease.
type GlobalBidAskRatioIncreaseDecreaseParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBidAskRatioIncreaseDecreaseParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBidAskRatioIncreaseDecreaseParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBidsIncreaseDecreaseParams contains query parameters for GlobalBidsIncreaseDecrease.
type GlobalBidsIncreaseDecreaseParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBidsIncreaseDecreaseParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBidsIncreaseDecreaseParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBotTrackerParams contains query parameters for GlobalBotTracker.
type GlobalBotTrackerParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBotTrackerParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBotTrackerParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBuySellTradeCountRatioParams contains query parameters for GlobalBuySellTradeCountRatio.
type GlobalBuySellTradeCountRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBuySellTradeCountRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBuySellTradeCountRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalBuyVolumeParams contains query parameters for GlobalBuyVolume.
type GlobalBuyVolumeParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalBuyVolumeParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalBuyVolumeParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalCombinedBookParams contains query parameters for GlobalCombinedBook.
type GlobalCombinedBookParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalCombinedBookParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, false, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalCombinedBookParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalFundingRateParams contains query parameters for GlobalFundingRate.
type GlobalFundingRateParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalFundingRateParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalFundingRateParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalGlobalAccountsParams contains query parameters for GlobalGlobalAccounts.
type GlobalGlobalAccountsParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalGlobalAccountsParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalGlobalAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalLimitOrderAverageSizeParams contains query parameters for GlobalLimitOrderAverageSize.
type GlobalLimitOrderAverageSizeParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalLimitOrderAverageSizeParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalLimitOrderAverageSizeParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalLimitOrderCountParams contains query parameters for GlobalLimitOrderCount.
type GlobalLimitOrderCountParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalLimitOrderCountParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalLimitOrderCountParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalLimitOrderCountRatioParams contains query parameters for GlobalLimitOrderCountRatio.
type GlobalLimitOrderCountRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalLimitOrderCountRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalLimitOrderCountRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalLiquidationCountParams contains query parameters for GlobalLiquidationCount.
type GlobalLiquidationCountParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, perp_stable, perp_coin Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalLiquidationCountParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalLiquidationCountParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalLiquidationSizeParams contains query parameters for GlobalLiquidationSize.
type GlobalLiquidationSizeParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, perp_stable, perp_coin Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalLiquidationSizeParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalLiquidationSizeParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalMarketImbalanceIndexParams contains query parameters for GlobalMarketImbalanceIndex.
type GlobalMarketImbalanceIndexParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalMarketImbalanceIndexParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalMarketImbalanceIndexParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalMarketOrderAverageSizeParams contains query parameters for GlobalMarketOrderAverageSize.
type GlobalMarketOrderAverageSizeParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalMarketOrderAverageSizeParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalMarketOrderAverageSizeParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalMarketOrderCountParams contains query parameters for GlobalMarketOrderCount.
type GlobalMarketOrderCountParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalMarketOrderCountParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalMarketOrderCountParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalMarketOrderCountRatioParams contains query parameters for GlobalMarketOrderCountRatio.
type GlobalMarketOrderCountRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalMarketOrderCountRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalMarketOrderCountRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalNetLongShortParams contains query parameters for GlobalNetLongShort.
type GlobalNetLongShortParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalNetLongShortParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalNetLongShortParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalNetLongShortDeltaParams contains query parameters for GlobalNetLongShortDelta.
type GlobalNetLongShortDeltaParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalNetLongShortDeltaParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalNetLongShortDeltaParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalOpenInterestDeltaParams contains query parameters for GlobalOpenInterestDelta.
type GlobalOpenInterestDeltaParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalOpenInterestDeltaParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalOpenInterestDeltaParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalParticipationRatioParams contains query parameters for GlobalParticipationRatio.
type GlobalParticipationRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalParticipationRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalParticipationRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalSellVolumeParams contains query parameters for GlobalSellVolume.
type GlobalSellVolumeParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalSellVolumeParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalSellVolumeParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalStopLossSizeParams contains query parameters for GlobalStopLossSize.
type GlobalStopLossSizeParams struct {
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Which series to return.
	Source *string `json:"-"`
	// Category of tickers to sum over.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalStopLossSizeParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, false); err != nil {
		return err
	}
	if err := validateOptionalEnum("source", p.Source, "longs", "shorts", "delta", "ratio"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalStopLossSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Source != nil {
		q.Set("source", string(*p.Source))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTakeProfitSizeParams contains query parameters for GlobalTakeProfitSize.
type GlobalTakeProfitSizeParams struct {
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Which series to return.
	Source *string `json:"-"`
	// Category of tickers to sum over.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTakeProfitSizeParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, false); err != nil {
		return err
	}
	if err := validateOptionalEnum("source", p.Source, "longs", "shorts", "delta", "ratio"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTakeProfitSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Source != nil {
		q.Set("source", string(*p.Source))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTopTraderAccountsParams contains query parameters for GlobalTopTraderAccounts.
type GlobalTopTraderAccountsParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTopTraderAccountsParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTopTraderAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTopTraderPositionsParams contains query parameters for GlobalTopTraderPositions.
type GlobalTopTraderPositionsParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTopTraderPositionsParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTopTraderPositionsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTradeCountParams contains query parameters for GlobalTradeCount.
type GlobalTradeCountParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTradeCountParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTradeCountParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	return q
}

// GlobalTraderSentimentGapParams contains query parameters for GlobalTraderSentimentGap.
type GlobalTraderSentimentGapParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTraderSentimentGapParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTraderSentimentGapParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTransferOfContractsParams contains query parameters for GlobalTransferOfContracts.
type GlobalTransferOfContractsParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTransferOfContractsParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTransferOfContractsParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalTrueRetailLongShortParams contains query parameters for GlobalTrueRetailLongShort.
type GlobalTrueRetailLongShortParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalTrueRetailLongShortParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalTrueRetailLongShortParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalVolumeDeltaParams contains query parameters for GlobalVolumeDelta.
type GlobalVolumeDeltaParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalVolumeDeltaParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalVolumeDeltaParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalVolumeRatioParams contains query parameters for GlobalVolumeRatio.
type GlobalVolumeRatioParams struct {
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalVolumeRatioParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalVolumeRatioParams) Values() url.Values {
	q := make(url.Values)
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalWhalePositionDominanceParams contains query parameters for GlobalWhalePositionDominance.
type GlobalWhalePositionDominanceParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalWhalePositionDominanceParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalWhalePositionDominanceParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// GlobalWhaleRetailDeltaParams contains query parameters for GlobalWhaleRetailDelta.
type GlobalWhaleRetailDeltaParams struct {
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, perp_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the category to filter the results by.
	Category *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p GlobalWhaleRetailDeltaParams) Validate() error {
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p GlobalWhaleRetailDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Category != nil {
		q.Set("category", string(*p.Category))
	}
	return q
}

// KlineParams contains query parameters for Kline.
type KlineParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p KlineParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p KlineParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// LeaderboardNotionalProfitParams contains query parameters for LeaderboardNotionalProfit.
type LeaderboardNotionalProfitParams struct {
	// This endpoint currently has no documented query parameters.
}

// Validate checks required parameters and documented enum/range constraints.
func (p LeaderboardNotionalProfitParams) Validate() error {
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LeaderboardNotionalProfitParams) Values() url.Values {
	q := make(url.Values)
	return q
}

// LeaderboardROEProfitParams contains query parameters for LeaderboardROEProfit.
type LeaderboardROEProfitParams struct {
	// This endpoint currently has no documented query parameters.
}

// Validate checks required parameters and documented enum/range constraints.
func (p LeaderboardROEProfitParams) Validate() error {
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LeaderboardROEProfitParams) Values() url.Values {
	q := make(url.Values)
	return q
}

// LimitOrderAverageSizeParams contains query parameters for LimitOrderAverageSize.
type LimitOrderAverageSizeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LimitOrderAverageSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LimitOrderAverageSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// LimitOrderCountParams contains query parameters for LimitOrderCount.
type LimitOrderCountParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LimitOrderCountParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LimitOrderCountParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// LimitOrderCountRatioParams contains query parameters for LimitOrderCountRatio.
type LimitOrderCountRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LimitOrderCountRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LimitOrderCountRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// LiquidationParams contains query parameters for Liquidation.
type LiquidationParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// LiquidationHeatmapParams contains query parameters for LiquidationHeatmap.
type LiquidationHeatmapParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid lookback: 12h: 12 hours | 1 Min timeframe 1d: 1 day | 5 Min timeframe 3d: 3 days | 5 Min timeframe 7d: 7 days | 5 .
	Lookback *string `json:"-"`
	// Please enter the valid leverage: L1: Highest Leverage L2: High Leverage L3: Medium Leverage L4: Low Leverage L5: Lowest Leverage all: L1,.
	Leverage *string `json:"-"`
	// Please enter the exchange for the ohlcgraph.
	OHLCGraph *string `json:"-"`
	// Please enter valid scale, (e.g.
	Scaling *string `json:"-"`
	// Please enter the valid timestamp.If you do not enter any timestamp, the default will be the current time (e.g.
	Timestamp *int64 `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationHeatmapParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if err := validateOptionalEnum("lookback", p.Lookback, "12h", "1d", "3d", "7d", "1m", "3m", "6m", "1y", "2y"); err != nil {
		return err
	}
	if err := validateOptionalEnum("leverage", p.Leverage, "L1", "L2", "L3", "L4", "L5", "all"); err != nil {
		return err
	}
	if err := validateOptionalEnum("scaling", p.Scaling, "relative", "max"); err != nil {
		return err
	}
	if err := validateUnixField("timestamp", p.Timestamp); err != nil {
		return err
	}
	if err := validateOHLCGraph(p.Exchange, p.OHLCGraph); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationHeatmapParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	if p.Lookback != nil {
		q.Set("lookback", string(*p.Lookback))
	}
	if p.Leverage != nil {
		q.Set("leverage", string(*p.Leverage))
	}
	if p.OHLCGraph != nil {
		q.Set("ohlcgraph", string(*p.OHLCGraph))
	}
	if p.Scaling != nil {
		q.Set("scaling", string(*p.Scaling))
	}
	setInt64Ptr(q, "timestamp", p.Timestamp)
	return q
}

// LiquidationLevelsParams contains query parameters for LiquidationLevels.
type LiquidationLevelsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// The leverage level(s) for the liquidation levels.
	Leverage *string `json:"-"`
	// The position type for the liquidation levels, only a single value is allowed.
	Position *string `json:"-"`
	// Please enter the valid timestamp.
	Timestamp *int64 `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationLevelsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if err := validateCSVEnum("leverage", p.Leverage, "all", "low", "medium", "high"); err != nil {
		return err
	}
	if err := validateOptionalEnum("position", p.Position, "all", "long", "short"); err != nil {
		return err
	}
	if err := validateUnixField("timestamp", p.Timestamp); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationLevelsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	if p.Leverage != nil {
		q.Set("leverage", string(*p.Leverage))
	}
	if p.Position != nil {
		q.Set("position", string(*p.Position))
	}
	setInt64Ptr(q, "timestamp", p.Timestamp)
	return q
}

// LiquidationLevelsCountParams contains query parameters for LiquidationLevelsCount.
type LiquidationLevelsCountParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationLevelsCountParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationLevelsCountParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// LiquidationLevelsSizeParams contains query parameters for LiquidationLevelsSize.
type LiquidationLevelsSizeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationLevelsSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationLevelsSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// LiquidationLevelsTradingViewParams contains query parameters for LiquidationLevelsTradingView.
type LiquidationLevelsTradingViewParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timestamp.If you do not enter any timestamp, the default will be the current time (e.g.
	Timestamp *int64 `json:"-"`
	// The leverage level(s) for the liquidation levels.
	Leverage *string `json:"-"`
	// The position type for the liquidation levels, only a single value is allowed.
	Position *string `json:"-"`
	// The size tier of the liquidation levels, with tier 1 being the smallest (most granular) and tier 3 being the largest (least granular).
	Tier *string `json:"-"`
	// The duration (in days) that the liquidation level has been open.
	OpenDuration *string `json:"-"`
	// The open interest delta divided by volume, representing the ratio of positions entering or exiting on that volume.
	OIDV *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p LiquidationLevelsTradingViewParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if err := validateUnixField("timestamp", p.Timestamp); err != nil {
		return err
	}
	if err := validateCSVEnum("leverage", p.Leverage, "all", "low", "medium", "high"); err != nil {
		return err
	}
	if err := validateOptionalEnum("position", p.Position, "all", "long", "short"); err != nil {
		return err
	}
	if err := validateIntegerStringRange("tier", p.Tier, 1, 3); err != nil {
		return err
	}
	if err := validateIntegerStringRange("openDuration", p.OpenDuration, 1, 99); err != nil {
		return err
	}
	if err := validateOIDV(p.OIDV); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p LiquidationLevelsTradingViewParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setInt64Ptr(q, "timestamp", p.Timestamp)
	if p.Leverage != nil {
		q.Set("leverage", string(*p.Leverage))
	}
	if p.Position != nil {
		q.Set("position", string(*p.Position))
	}
	if p.Tier != nil {
		q.Set("tier", string(*p.Tier))
	}
	if p.OpenDuration != nil {
		q.Set("openDuration", string(*p.OpenDuration))
	}
	if p.OIDV != nil {
		q.Set("oidv", string(*p.OIDV))
	}
	return q
}

// MarginLendingRatioParams contains query parameters for MarginLendingRatio.
type MarginLendingRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p MarginLendingRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p MarginLendingRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// MarketImbalanceIndexParams contains query parameters for MarketImbalanceIndex.
type MarketImbalanceIndexParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p MarketImbalanceIndexParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p MarketImbalanceIndexParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	return q
}

// MarketOrderAverageSizeParams contains query parameters for MarketOrderAverageSize.
type MarketOrderAverageSizeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p MarketOrderAverageSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p MarketOrderAverageSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// MarketOrderCountParams contains query parameters for MarketOrderCount.
type MarketOrderCountParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p MarketOrderCountParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p MarketOrderCountParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// MarketOrderCountRatioParams contains query parameters for MarketOrderCountRatio.
type MarketOrderCountRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p MarketOrderCountRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p MarketOrderCountRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// NetLongShortParams contains query parameters for NetLongShort.
type NetLongShortParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p NetLongShortParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p NetLongShortParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// NetLongShortDeltaParams contains query parameters for NetLongShortDelta.
type NetLongShortDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p NetLongShortDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p NetLongShortDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// NetPositionsHeatmapDataParams contains query parameters for NetPositionsHeatmapData.
type NetPositionsHeatmapDataParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid graphType.
	GraphType string `json:"-"`
	// Please enter the valid lookback: 12h: 12 hours | 1 Min timeframe 1d: 1 day | 5 Min timeframe 3d: 3 days | 5 Min timeframe 7d: 7 days | 5 .
	Lookback *string `json:"-"`
	// Please enter the valid timestamp.
	Timestamp *int64 `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p NetPositionsHeatmapDataParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if isBlank(p.GraphType) {
		return newParamError("graphType", "is required")
	}
	if err := validateEnumValue("graphType", p.GraphType, "netLongs", "netShorts", "netLongShortDelta", "openInterest"); err != nil {
		return err
	}
	if err := validateOptionalEnum("lookback", p.Lookback, "12h", "1d", "3d", "7d", "1m", "3m", "6m", "1y", "2y"); err != nil {
		return err
	}
	if err := validateUnixField("timestamp", p.Timestamp); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p NetPositionsHeatmapDataParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "graphType", string(p.GraphType))
	if p.Lookback != nil {
		q.Set("lookback", string(*p.Lookback))
	}
	setInt64Ptr(q, "timestamp", p.Timestamp)
	return q
}

// OpenInterestParams contains query parameters for OpenInterest.
type OpenInterestParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p OpenInterestParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p OpenInterestParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// OpenInterestDeltaParams contains query parameters for OpenInterestDelta.
type OpenInterestDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p OpenInterestDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p OpenInterestDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// ParticipationRatioParams contains query parameters for ParticipationRatio.
type ParticipationRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p ParticipationRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p ParticipationRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// PingParams contains query parameters for Ping.
type PingParams struct {
	// This endpoint currently has no documented query parameters.
}

// Validate checks required parameters and documented enum/range constraints.
func (p PingParams) Validate() error {
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p PingParams) Values() url.Values {
	q := make(url.Values)
	return q
}

// PreviousDayLevelParams contains query parameters for PreviousDayLevel.
type PreviousDayLevelParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p PreviousDayLevelParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p PreviousDayLevelParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// PreviousMonthLevelParams contains query parameters for PreviousMonthLevel.
type PreviousMonthLevelParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p PreviousMonthLevelParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p PreviousMonthLevelParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// PreviousWeekLevelParams contains query parameters for PreviousWeekLevel.
type PreviousWeekLevelParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p PreviousWeekLevelParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p PreviousWeekLevelParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// ProfilesToolDataParams contains query parameters for ProfilesToolData.
type ProfilesToolDataParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid lookback, The difference between 30d and m (This Month) is that 30d represents a rolling 30-day period, while m re.
	Lookback *string `json:"-"`
	// Please enter the valid profile type.
	ProfileType string `json:"-"`
	// Please enter the valid precision.
	Precision *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p ProfilesToolDataParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if err := validateOptionalEnum("lookback", p.Lookback, "d", "w", "m", "qtr", "y", "1d", "7d", "30d", "90d", "365d"); err != nil {
		return err
	}
	if isBlank(p.ProfileType) {
		return newParamError("profileType", "is required")
	}
	if err := validateEnumValue("profileType", p.ProfileType, "netLongs", "netShorts", "netLongShortDelta", "openInterestDelta", "openPositions", "buySell", "volume", "volumeDelta", "liquidations", "liquidationDelta"); err != nil {
		return err
	}
	if err := validateIntegerStringRange("precision", p.Precision, 0, 5); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p ProfilesToolDataParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	if p.Lookback != nil {
		q.Set("lookback", string(*p.Lookback))
	}
	setString(q, "profileType", string(p.ProfileType))
	if p.Precision != nil {
		q.Set("precision", string(*p.Precision))
	}
	return q
}

// SellVolumeParams contains query parameters for SellVolume.
type SellVolumeParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p SellVolumeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p SellVolumeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// SlippageParams contains query parameters for Slippage.
type SlippageParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Please enter the valid tradeType, Available values: (all, buy, sell, delta) Default: all.
	TradeType *string `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p SlippageParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateOptionalEnum("tradeType", p.TradeType, "all", "buy", "sell", "delta"); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p SlippageParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.TradeType != nil {
		q.Set("tradeType", string(*p.TradeType))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// SqueezeIntensityParams contains query parameters for SqueezeIntensity.
type SqueezeIntensityParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p SqueezeIntensityParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p SqueezeIntensityParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// StablecoinPremiumP2PParams contains query parameters for StablecoinPremiumP2P.
type StablecoinPremiumP2PParams struct {
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p StablecoinPremiumP2PParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p StablecoinPremiumP2PParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// StopLossSizeParams contains query parameters for StopLossSize.
type StopLossSizeParams struct {
	// Please enter the valid ticker.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Which series to return.
	Source *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p StopLossSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, false); err != nil {
		return err
	}
	if err := validateOptionalEnum("source", p.Source, "longs", "shorts", "delta", "ratio"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p StopLossSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Source != nil {
		q.Set("source", string(*p.Source))
	}
	return q
}

// StopLossSpreadParams contains query parameters for StopLossSpread.
type StopLossSpreadParams struct {
	// Please enter the valid ticker.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Which series to return.
	Metric *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p StopLossSpreadParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateOptionalEnum("metric", p.Metric, "max", "average"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p StopLossSpreadParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Metric != nil {
		q.Set("metric", string(*p.Metric))
	}
	return q
}

// TakeProfitSizeParams contains query parameters for TakeProfitSize.
type TakeProfitSizeParams struct {
	// Please enter the valid ticker.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or two depth values separated by a comma to define a range.
	Depth *string `json:"-"`
	// Which series to return.
	Source *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TakeProfitSizeParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateDepthMode(p.Depth, true, false); err != nil {
		return err
	}
	if err := validateOptionalEnum("source", p.Source, "longs", "shorts", "delta", "ratio"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TakeProfitSizeParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Depth != nil {
		q.Set("depth", string(*p.Depth))
	}
	if p.Source != nil {
		q.Set("source", string(*p.Source))
	}
	return q
}

// TakeProfitSpreadParams contains query parameters for TakeProfitSpread.
type TakeProfitSpreadParams struct {
	// Please enter the valid ticker.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, enter a single exchange: hyperliquid_perp_stable (crypto perps, e.g.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime as unix seconds.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime as unix seconds.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Which series to return.
	Metric *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TakeProfitSpreadParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateOptionalEnum("metric", p.Metric, "max", "average"); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TakeProfitSpreadParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Metric != nil {
		q.Set("metric", string(*p.Metric))
	}
	return q
}

// TopTraderAccountsParams contains query parameters for TopTraderAccounts.
type TopTraderAccountsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderAccountsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderAccountsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TopTraderAverageLeverageDeltaParams contains query parameters for TopTraderAverageLeverageDelta.
type TopTraderAverageLeverageDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderAverageLeverageDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderAverageLeverageDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TopTraderAverageLeverageUsedParams contains query parameters for TopTraderAverageLeverageUsed.
type TopTraderAverageLeverageUsedParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderAverageLeverageUsedParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderAverageLeverageUsedParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TopTraderMarginUsedParams contains query parameters for TopTraderMarginUsed.
type TopTraderMarginUsedParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderMarginUsedParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderMarginUsedParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TopTraderMarginUsedDeltaParams contains query parameters for TopTraderMarginUsedDelta.
type TopTraderMarginUsedDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderMarginUsedDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderMarginUsedDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TopTraderPositionsParams contains query parameters for TopTraderPositions.
type TopTraderPositionsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TopTraderPositionsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TopTraderPositionsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TradeCountParams contains query parameters for TradeCount.
type TradeCountParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TradeCountParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TradeCountParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	return q
}

// TraderSentimentGapParams contains query parameters for TraderSentimentGap.
type TraderSentimentGapParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TraderSentimentGapParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TraderSentimentGapParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TransferOfContractsParams contains query parameters for TransferOfContracts.
type TransferOfContractsParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes, Available values: (all, perp_stable, per_coin) Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TransferOfContractsParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TransferOfContractsParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TrueRetailLongShortParams contains query parameters for TrueRetailLongShort.
type TrueRetailLongShortParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TrueRetailLongShortParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TrueRetailLongShortParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// TwitterParams contains query parameters for Twitter.
type TwitterParams struct {
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p TwitterParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p TwitterParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// UserBotRatioParams contains query parameters for UserBotRatio.
type UserBotRatioParams struct {
	// This endpoint currently has no documented query parameters.
}

// Validate checks required parameters and documented enum/range constraints.
func (p UserBotRatioParams) Validate() error {
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p UserBotRatioParams) Values() url.Values {
	q := make(url.Values)
	return q
}

// VolumeDeltaParams contains query parameters for VolumeDelta.
type VolumeDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p VolumeDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p VolumeDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// VolumeRatioParams contains query parameters for VolumeRatio.
type VolumeRatioParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single or multiple exchange with comma separated.
	Exchange *Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the limit size.
	Limit *int `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Please enter the valid marketTypes : all, spot, perpetuals Default: all.
	MarketTypes *MarketType `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter one or multiple bucket numbers (1-7) separated by commas to aggregate specific size ranges.
	Bucket *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p VolumeRatioParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateBucket(p.Bucket); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p VolumeRatioParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	if p.Exchange != nil {
		q.Set("exchange", string(*p.Exchange))
	}
	setString(q, "timeframe", string(p.Timeframe))
	setIntPtr(q, "limit", p.Limit)
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.MarketTypes != nil {
		q.Set("marketTypes", string(*p.MarketTypes))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Bucket != nil {
		q.Set("bucket", string(*p.Bucket))
	}
	return q
}

// WBTCMintBurnParams contains query parameters for WBTCMintBurn.
type WBTCMintBurnParams struct {
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
	// You can enter wbtc mint burn member position.
	Member *string `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p WBTCMintBurnParams) Validate() error {
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p WBTCMintBurnParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	if p.Member != nil {
		q.Set("member", string(*p.Member))
	}
	return q
}

// WhalePositionDominanceParams contains query parameters for WhalePositionDominance.
type WhalePositionDominanceParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p WhalePositionDominanceParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, false); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p WhalePositionDominanceParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}

// WhaleRetailDeltaParams contains query parameters for WhaleRetailDelta.
type WhaleRetailDeltaParams struct {
	// Please enter the valid coin.
	Coin Coin `json:"-"`
	// Please enter the valid exchange, you can enter single exchange.
	Exchange Exchange `json:"-"`
	// Please enter the valid timeframe: 1m: 1 minute 5m: 5 minutes 15m: 15 minutes 1h: 1 hour 4h: 4 hours 1d: 1 day.
	Timeframe Timeframe `json:"-"`
	// Please enter the valid startTime.
	StartTime *int64 `json:"-"`
	// Please enter the valid endTime.
	EndTime *int64 `json:"-"`
	// Please enter the valid limit size.
	Limit *int `json:"-"`
	// If desc, will sort results newest first.
	Sort *Sort `json:"-"`
	// Enter an advanced filter option.
	AdvanceFilter *AdvanceFilter `json:"-"`
}

// Validate checks required parameters and documented enum/range constraints.
func (p WhaleRetailDeltaParams) Validate() error {
	if isBlank(p.Coin) {
		return newParamError("coin", "is required")
	}
	if isBlank(p.Exchange) {
		return newParamError("exchange", "is required")
	}
	if !p.Timeframe.Valid() {
		return newParamError("timeframe", "is required and must be one of 1m, 5m, 15m, 1h, 4h, 1d")
	}
	if err := validateLimit("limit", p.Limit); err != nil {
		return err
	}
	if err := validateSort(p.Sort); err != nil {
		return err
	}
	if err := validateAdvanceFilterMode(p.AdvanceFilter, true); err != nil {
		return err
	}
	if err := validateTimeRange(p.StartTime, p.EndTime); err != nil {
		return err
	}
	return nil
}

// Values converts the parameters to url.Values. Call Validate before using Values.
func (p WhaleRetailDeltaParams) Values() url.Values {
	q := make(url.Values)
	setString(q, "coin", string(p.Coin))
	setString(q, "exchange", string(p.Exchange))
	setString(q, "timeframe", string(p.Timeframe))
	setInt64Ptr(q, "startTime", p.StartTime)
	setInt64Ptr(q, "endTime", p.EndTime)
	setIntPtr(q, "limit", p.Limit)
	if p.Sort != nil {
		q.Set("sort", string(*p.Sort))
	}
	if p.AdvanceFilter != nil {
		q.Set("advanceFilter", string(*p.AdvanceFilter))
	}
	return q
}
