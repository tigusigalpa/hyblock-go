// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Orderflow and open-interest endpoints.

// AnchoredCVD retrieves Anchored CVD.
//
// Endpoint: GET /volumeDelta
// Documentation: https://docs.hyblockcapital.com/anchored-cvd
//
// Deprecated: Hyblock deprecates GET /anchoredCVD. This compatibility method calls the documented replacement GET /volumeDelta; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredCVD(ctx context.Context, params AnchoredCVDParams) (*VolumeDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out VolumeDeltaResponse
	if err := c.getJSON(ctx, "/volumeDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredOIDelta retrieves Anchored OI Delta.
//
// Endpoint: GET /openInterestDelta
// Documentation: https://docs.hyblockcapital.com/anchored-oi-delta
//
// Deprecated: Hyblock deprecates GET /anchoredOIDelta. This compatibility method calls the documented replacement GET /openInterestDelta; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredOIDelta(ctx context.Context, params AnchoredOIDeltaParams) (*OpenInterestDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out OpenInterestDeltaResponse
	if err := c.getJSON(ctx, "/openInterestDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BotTracker retrieves Bot Tracker.
//
// Endpoint: GET /botTracker
// Documentation: https://docs.hyblockcapital.com/bot-tracker
func (c *Client) BotTracker(ctx context.Context, params BotTrackerParams) (*BotTrackerResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BotTrackerResponse
	if err := c.getJSON(ctx, "/botTracker", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BuySellTradeCountRatio retrieves Buy Sell Trade Count Ratio.
//
// Endpoint: GET /buySellTradeCountRatio
// Documentation: https://docs.hyblockcapital.com/buy-sell-trade-count-ratio
func (c *Client) BuySellTradeCountRatio(ctx context.Context, params BuySellTradeCountRatioParams) (*BuySellTradeCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BuySellTradeCountRatioResponse
	if err := c.getJSON(ctx, "/buySellTradeCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BuyVolume retrieves Buy volume.
//
// Endpoint: GET /buyVolume
// Documentation: https://docs.hyblockcapital.com/buy-volume
func (c *Client) BuyVolume(ctx context.Context, params BuyVolumeParams) (*BuyVolumeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BuyVolumeResponse
	if err := c.getJSON(ctx, "/buyVolume", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ExchangePremium retrieves Exchange Premium.
//
// Endpoint: GET /exchangePremium
// Documentation: https://docs.hyblockcapital.com/exchange-premium
func (c *Client) ExchangePremium(ctx context.Context, params ExchangePremiumParams) (*ExchangePremiumResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out ExchangePremiumResponse
	if err := c.getJSON(ctx, "/exchangePremium", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Kline retrieves Kline.
//
// Endpoint: GET /klines
// Documentation: https://docs.hyblockcapital.com/kline
func (c *Client) Kline(ctx context.Context, params KlineParams) (*KlinesResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out KlinesResponse
	if err := c.getJSON(ctx, "/klines", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LimitOrderAverageSize retrieves Limit Order Average Size.
//
// Endpoint: GET /limitOrderAverageSize
// Documentation: https://docs.hyblockcapital.com/limit-order-average-size
func (c *Client) LimitOrderAverageSize(ctx context.Context, params LimitOrderAverageSizeParams) (*LimitOrderAverageSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderAverageSizeResponse
	if err := c.getJSON(ctx, "/limitOrderAverageSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LimitOrderCount retrieves Limit Order Count.
//
// Endpoint: GET /limitOrderCount
// Documentation: https://docs.hyblockcapital.com/limit-order-count
func (c *Client) LimitOrderCount(ctx context.Context, params LimitOrderCountParams) (*LimitOrderCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderCountResponse
	if err := c.getJSON(ctx, "/limitOrderCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LimitOrderCountRatio retrieves Limit Order Count Ratio.
//
// Endpoint: GET /limitOrderCountRatio
// Documentation: https://docs.hyblockcapital.com/limit-order-count-ratio
func (c *Client) LimitOrderCountRatio(ctx context.Context, params LimitOrderCountRatioParams) (*LimitOrderCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderCountRatioResponse
	if err := c.getJSON(ctx, "/limitOrderCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarketOrderAverageSize retrieves Market Order Average Size.
//
// Endpoint: GET /marketOrderAverageSize
// Documentation: https://docs.hyblockcapital.com/market-order-average-size
func (c *Client) MarketOrderAverageSize(ctx context.Context, params MarketOrderAverageSizeParams) (*MarketOrderAverageSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderAverageSizeResponse
	if err := c.getJSON(ctx, "/marketOrderAverageSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarketOrderCount retrieves Market Order Count.
//
// Endpoint: GET /marketOrderCount
// Documentation: https://docs.hyblockcapital.com/market-order-count
func (c *Client) MarketOrderCount(ctx context.Context, params MarketOrderCountParams) (*MarketOrderCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderCountResponse
	if err := c.getJSON(ctx, "/marketOrderCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarketOrderCountRatio retrieves Market Order Count Ratio.
//
// Endpoint: GET /marketOrderCountRatio
// Documentation: https://docs.hyblockcapital.com/market-order-count-ratio
func (c *Client) MarketOrderCountRatio(ctx context.Context, params MarketOrderCountRatioParams) (*MarketOrderCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderCountRatioResponse
	if err := c.getJSON(ctx, "/marketOrderCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OpenInterest retrieves Open Interest.
//
// Endpoint: GET /openInterest
// Documentation: https://docs.hyblockcapital.com/open-interest
func (c *Client) OpenInterest(ctx context.Context, params OpenInterestParams) (*OpenInterestResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out OpenInterestResponse
	if err := c.getJSON(ctx, "/openInterest", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FetchAllOpenInterest retrieves the complete open-interest series for the requested startTime/endTime range using the SDK pagination guardrails.
func (c *Client) FetchAllOpenInterest(ctx context.Context, params OpenInterestParams) ([]Candle, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	return FetchAll[Candle](ctx, c, "/openInterest", q)
}

// OpenInterestDelta retrieves Open Interest Delta.
//
// Endpoint: GET /openInterestDelta
// Documentation: https://docs.hyblockcapital.com/open-interest-delta
func (c *Client) OpenInterestDelta(ctx context.Context, params OpenInterestDeltaParams) (*OpenInterestDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out OpenInterestDeltaResponse
	if err := c.getJSON(ctx, "/openInterestDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ParticipationRatio retrieves Participation Ratio.
//
// Endpoint: GET /participationRatio
// Documentation: https://docs.hyblockcapital.com/participation-ratio
func (c *Client) ParticipationRatio(ctx context.Context, params ParticipationRatioParams) (*ParticipationRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out ParticipationRatioResponse
	if err := c.getJSON(ctx, "/participationRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviousDayLevel retrieves Previous Day Level.
//
// Endpoint: GET /pdLevels
// Documentation: https://docs.hyblockcapital.com/previous-day-level
func (c *Client) PreviousDayLevel(ctx context.Context, params PreviousDayLevelParams) (*PreviousDayLevelResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out PreviousDayLevelResponse
	if err := c.getJSON(ctx, "/pdLevels", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviousMonthLevel retrieves Previous Month Level.
//
// Endpoint: GET /pmLevels
// Documentation: https://docs.hyblockcapital.com/previous-month-level
func (c *Client) PreviousMonthLevel(ctx context.Context, params PreviousMonthLevelParams) (*PreviousMonthLevelResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out PreviousMonthLevelResponse
	if err := c.getJSON(ctx, "/pmLevels", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviousWeekLevel retrieves Previous Week Level.
//
// Endpoint: GET /pwLevels
// Documentation: https://docs.hyblockcapital.com/previous-week-level
func (c *Client) PreviousWeekLevel(ctx context.Context, params PreviousWeekLevelParams) (*PreviousWeekLevelResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out PreviousWeekLevelResponse
	if err := c.getJSON(ctx, "/pwLevels", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SellVolume retrieves Sell volume.
//
// Endpoint: GET /sellVolume
// Documentation: https://docs.hyblockcapital.com/sell-volume
func (c *Client) SellVolume(ctx context.Context, params SellVolumeParams) (*SellVolumeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out SellVolumeResponse
	if err := c.getJSON(ctx, "/sellVolume", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Slippage retrieves Slippage.
//
// Endpoint: GET /slippage
// Documentation: https://docs.hyblockcapital.com/slippage
func (c *Client) Slippage(ctx context.Context, params SlippageParams) (*SlippageResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out SlippageResponse
	if err := c.getJSON(ctx, "/slippage", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TradeCount retrieves Trade Count.
//
// Endpoint: GET /tradeCount
// Documentation: https://docs.hyblockcapital.com/trade-count-47188380e0
func (c *Client) TradeCount(ctx context.Context, params TradeCountParams) (*TradeCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TradeCountResponse
	if err := c.getJSON(ctx, "/tradeCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TransferOfContracts retrieves Transfer Of Contracts.
//
// Endpoint: GET /transferOfContracts
// Documentation: https://docs.hyblockcapital.com/transfer-of-contracts
func (c *Client) TransferOfContracts(ctx context.Context, params TransferOfContractsParams) (*TransferOfContractsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TransferOfContractsResponse
	if err := c.getJSON(ctx, "/transferOfContracts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VolumeDelta retrieves Volume delta.
//
// Endpoint: GET /volumeDelta
// Documentation: https://docs.hyblockcapital.com/volume-delta
func (c *Client) VolumeDelta(ctx context.Context, params VolumeDeltaParams) (*VolumeDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out VolumeDeltaResponse
	if err := c.getJSON(ctx, "/volumeDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// VolumeRatio retrieves Volume ratio.
//
// Endpoint: GET /volumeRatio
// Documentation: https://docs.hyblockcapital.com/volume-ratio
func (c *Client) VolumeRatio(ctx context.Context, params VolumeRatioParams) (*VolumeRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out VolumeRatioResponse
	if err := c.getJSON(ctx, "/volumeRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
