// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Per-exchange orderbook endpoints.

// AsksIncreaseDecrease retrieves Asks Increase Decrease.
//
// Endpoint: GET /asksIncreaseDecrease
// Documentation: https://docs.hyblockcapital.com/asks-increase-decrease
func (c *Client) AsksIncreaseDecrease(ctx context.Context, params AsksIncreaseDecreaseParams) (*AsksIncreaseDecreaseResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out AsksIncreaseDecreaseResponse
	if err := c.getJSON(ctx, "/asksIncreaseDecrease", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BestBidAsk retrieves Best Bid Ask.
//
// Endpoint: GET /bestBidAsk
// Documentation: https://docs.hyblockcapital.com/best-bid-ask
func (c *Client) BestBidAsk(ctx context.Context, params BestBidAskParams) (*BestBidAskResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BestBidAskResponse
	if err := c.getJSON(ctx, "/bestBidAsk", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidAsk retrieves Bid Ask.
//
// Endpoint: GET /bidAsk
// Documentation: https://docs.hyblockcapital.com/bid-ask
func (c *Client) BidAsk(ctx context.Context, params BidAskParams) (*BidAskResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidAskResponse
	if err := c.getJSON(ctx, "/bidAsk", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidAskDelta retrieves Bid Ask Delta.
//
// Endpoint: GET /bidAskDelta
// Documentation: https://docs.hyblockcapital.com/bid-ask-delta
func (c *Client) BidAskDelta(ctx context.Context, params BidAskDeltaParams) (*BidAskDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidAskDeltaResponse
	if err := c.getJSON(ctx, "/bidAskDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidAskRatio retrieves Bid Ask Ratio.
//
// Endpoint: GET /bidAskRatio
// Documentation: https://docs.hyblockcapital.com/bid-ask-ratio
func (c *Client) BidAskRatio(ctx context.Context, params BidAskRatioParams) (*BidAskRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidAskRatioResponse
	if err := c.getJSON(ctx, "/bidAskRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidAskRatioDiff retrieves Bid Ask Ratio Diff.
//
// Endpoint: GET /bidAskRatioDiff
// Documentation: https://docs.hyblockcapital.com/bid-ask-ratio-diff
func (c *Client) BidAskRatioDiff(ctx context.Context, params BidAskRatioDiffParams) (*BidAskRatioDiffResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidAskRatioDiffResponse
	if err := c.getJSON(ctx, "/bidAskRatioDiff", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidsAskSpread retrieves Bid Ask Spread.
//
// Endpoint: GET /bidsAskSpread
// Documentation: https://docs.hyblockcapital.com/bids-ask-spread
func (c *Client) BidsAskSpread(ctx context.Context, params BidsAskSpreadParams) (*BidsAskSpreadResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidsAskSpreadResponse
	if err := c.getJSON(ctx, "/bidsAskSpread", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BidsIncreaseDecrease retrieves Bids Increase Decrease.
//
// Endpoint: GET /bidsIncreaseDecrease
// Documentation: https://docs.hyblockcapital.com/bids-increase-decrease
func (c *Client) BidsIncreaseDecrease(ctx context.Context, params BidsIncreaseDecreaseParams) (*BidsIncreaseDecreaseResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BidsIncreaseDecreaseResponse
	if err := c.getJSON(ctx, "/bidsIncreaseDecrease", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CombinedBook retrieves Combined Book.
//
// Endpoint: GET /combinedBook
// Documentation: https://docs.hyblockcapital.com/combined-book
func (c *Client) CombinedBook(ctx context.Context, params CombinedBookParams) (*CombinedBookResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out CombinedBookResponse
	if err := c.getJSON(ctx, "/combinedBook", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarketImbalanceIndex retrieves Market Imbalance Index.
//
// Endpoint: GET /marketImbalanceIndex
// Documentation: https://docs.hyblockcapital.com/market-imbalance-index
func (c *Client) MarketImbalanceIndex(ctx context.Context, params MarketImbalanceIndexParams) (*MarketImbalanceIndexResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketImbalanceIndexResponse
	if err := c.getJSON(ctx, "/marketImbalanceIndex", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StopLossSize retrieves Stop Loss Size.
//
// Endpoint: GET /stopLossSize
// Documentation: https://docs.hyblockcapital.com/stop-loss-size-47188381e0
func (c *Client) StopLossSize(ctx context.Context, params StopLossSizeParams) (*StopLossSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out StopLossSizeResponse
	if err := c.getJSON(ctx, "/stopLossSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StopLossSpread retrieves Stop Loss Spread.
//
// Endpoint: GET /stopLossSpread
// Documentation: https://docs.hyblockcapital.com/stop-loss-spread-47188382e0
func (c *Client) StopLossSpread(ctx context.Context, params StopLossSpreadParams) (*StopLossSpreadResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out StopLossSpreadResponse
	if err := c.getJSON(ctx, "/stopLossSpread", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TakeProfitSize retrieves Take Profit Size.
//
// Endpoint: GET /takeProfitSize
// Documentation: https://docs.hyblockcapital.com/take-profit-size-47188383e0
func (c *Client) TakeProfitSize(ctx context.Context, params TakeProfitSizeParams) (*TakeProfitSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TakeProfitSizeResponse
	if err := c.getJSON(ctx, "/takeProfitSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TakeProfitSpread retrieves Take Profit Spread.
//
// Endpoint: GET /takeProfitSpread
// Documentation: https://docs.hyblockcapital.com/take-profit-spread-47188384e0
func (c *Client) TakeProfitSpread(ctx context.Context, params TakeProfitSpreadParams) (*TakeProfitSpreadResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TakeProfitSpreadResponse
	if err := c.getJSON(ctx, "/takeProfitSpread", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
