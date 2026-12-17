// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Liquidation and leverage endpoints.

// AnchoredLiquidationLevelsCount retrieves Anchored Liquidation Levels Count.
//
// Endpoint: GET /liqLevelsCount
// Documentation: https://docs.hyblockcapital.com/anchored-liquidation-levels-count
//
// Deprecated: Hyblock deprecates GET /anchoredLiqLevelsCount. This compatibility method calls the documented replacement GET /liqLevelsCount; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredLiquidationLevelsCount(ctx context.Context, params AnchoredLiquidationLevelsCountParams) (*LiqLevelsCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiqLevelsCountResponse
	if err := c.getJSON(ctx, "/liqLevelsCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredLiquidationLevelsSize retrieves Anchored Liquidation Levels Size.
//
// Endpoint: GET /liqLevelsSize
// Documentation: https://docs.hyblockcapital.com/anchored-liquidation-levels-size
//
// Deprecated: Hyblock deprecates GET /anchoredLiqLevelsSize. This compatibility method calls the documented replacement GET /liqLevelsSize; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredLiquidationLevelsSize(ctx context.Context, params AnchoredLiquidationLevelsSizeParams) (*LiqLevelsSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiqLevelsSizeResponse
	if err := c.getJSON(ctx, "/liqLevelsSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CumulativeLiqLevel retrieves Cumulative Liquidation Level.
//
// Endpoint: GET /cumulativeLiqLevel
// Documentation: https://docs.hyblockcapital.com/cumulative-liq-level
func (c *Client) CumulativeLiqLevel(ctx context.Context, params CumulativeLiqLevelParams) (*CumulativeLiqLevelResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out CumulativeLiqLevelResponse
	if err := c.getJSON(ctx, "/cumulativeLiqLevel", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Liquidation retrieves Liquidation.
//
// Endpoint: GET /liquidation
// Documentation: https://docs.hyblockcapital.com/liquidation
func (c *Client) Liquidation(ctx context.Context, params LiquidationParams) (*LiquidationResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiquidationResponse
	if err := c.getJSON(ctx, "/liquidation", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LiquidationHeatmap retrieves Liquidation Heatmap.
//
// Endpoint: GET /liquidationHeatmap
// Documentation: https://docs.hyblockcapital.com/liquidation-heatmap
func (c *Client) LiquidationHeatmap(ctx context.Context, params LiquidationHeatmapParams) (*LiquidationHeatmapResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiquidationHeatmapResponse
	if err := c.getJSON(ctx, "/liquidationHeatmap", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LiquidationLevels retrieves Liquidation Levels.
//
// Endpoint: GET /liquidationLevels
// Documentation: https://docs.hyblockcapital.com/liquidation-levels
func (c *Client) LiquidationLevels(ctx context.Context, params LiquidationLevelsParams) (*LiquidationLevelResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiquidationLevelResponse
	if err := c.getJSON(ctx, "/liquidationLevels", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LiquidationLevelsCount retrieves Liquidation Levels Count.
//
// Endpoint: GET /liqLevelsCount
// Documentation: https://docs.hyblockcapital.com/liquidation-levels-count
func (c *Client) LiquidationLevelsCount(ctx context.Context, params LiquidationLevelsCountParams) (*LiqLevelsCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiqLevelsCountResponse
	if err := c.getJSON(ctx, "/liqLevelsCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LiquidationLevelsSize retrieves Liquidation Levels Size.
//
// Endpoint: GET /liqLevelsSize
// Documentation: https://docs.hyblockcapital.com/liquidation-levels-size
func (c *Client) LiquidationLevelsSize(ctx context.Context, params LiquidationLevelsSizeParams) (*LiqLevelsSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiqLevelsSizeResponse
	if err := c.getJSON(ctx, "/liqLevelsSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LiquidationLevelsTradingView retrieves Liquidation Levels TV.
//
// Endpoint: GET /liquidationLevelsTV
// Documentation: https://docs.hyblockcapital.com/liquidation-levels-trading-view
func (c *Client) LiquidationLevelsTradingView(ctx context.Context, params LiquidationLevelsTradingViewParams) (*LiquidationLevelsTVResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LiquidationLevelsTVResponse
	if err := c.getJSON(ctx, "/liquidationLevelsTV", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SqueezeIntensity retrieves Squeeze Intensity.
//
// Endpoint: GET /squeezeIntensity
// Documentation: https://docs.hyblockcapital.com/squeeze-intensity
func (c *Client) SqueezeIntensity(ctx context.Context, params SqueezeIntensityParams) (*SqueezeIntensityResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out SqueezeIntensityResponse
	if err := c.getJSON(ctx, "/squeezeIntensity", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderAverageLeverageDelta retrieves Top Trader Average Leverage Delta.
//
// Endpoint: GET /averageLeverageDelta
// Documentation: https://docs.hyblockcapital.com/top-trader-average-leverage-delta
func (c *Client) TopTraderAverageLeverageDelta(ctx context.Context, params TopTraderAverageLeverageDeltaParams) (*TopTraderAverageLeverageDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderAverageLeverageDeltaResponse
	if err := c.getJSON(ctx, "/averageLeverageDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderAverageLeverageUsed retrieves Top Trader Average Leverage Used.
//
// Endpoint: GET /averageLeverageUsed
// Documentation: https://docs.hyblockcapital.com/top-trader-average-leverage-used
func (c *Client) TopTraderAverageLeverageUsed(ctx context.Context, params TopTraderAverageLeverageUsedParams) (*TopTraderAverageLeverageUsedResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderAverageLeverageUsedResponse
	if err := c.getJSON(ctx, "/averageLeverageUsed", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderMarginUsed retrieves Top Trader Margin Used.
//
// Endpoint: GET /topTraderMarginUsed
// Documentation: https://docs.hyblockcapital.com/top-trader-margin-used
func (c *Client) TopTraderMarginUsed(ctx context.Context, params TopTraderMarginUsedParams) (*TopTraderMarginUsedResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderMarginUsedResponse
	if err := c.getJSON(ctx, "/topTraderMarginUsed", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderMarginUsedDelta retrieves Top Trader Margin Used Delta.
//
// Endpoint: GET /topTraderMarginUsedDelta
// Documentation: https://docs.hyblockcapital.com/top-trader-margin-used-delta
func (c *Client) TopTraderMarginUsedDelta(ctx context.Context, params TopTraderMarginUsedDeltaParams) (*TopTraderMarginUsedDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderMarginUsedDeltaResponse
	if err := c.getJSON(ctx, "/topTraderMarginUsedDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
