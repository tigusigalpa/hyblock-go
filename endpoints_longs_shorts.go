// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Longs and shorts endpoints.

// AnchoredCLS retrieves Anchored CLS.
//
// Endpoint: GET /netLongShort
// Documentation: https://docs.hyblockcapital.com/anchored-cls
//
// Deprecated: Hyblock deprecates GET /anchoredCLS. This compatibility method calls the documented replacement GET /netLongShort; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredCLS(ctx context.Context, params AnchoredCLSParams) (*NetLongShortResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortResponse
	if err := c.getJSON(ctx, "/netLongShort", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredCLSD retrieves Anchored CLSD.
//
// Endpoint: GET /netLongShortDelta
// Documentation: https://docs.hyblockcapital.com/anchored-clsd
//
// Deprecated: Hyblock deprecates GET /anchoredCLSD. This compatibility method calls the documented replacement GET /netLongShortDelta; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredCLSD(ctx context.Context, params AnchoredCLSDParams) (*NetLongShortDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortDeltaResponse
	if err := c.getJSON(ctx, "/netLongShortDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredGlobalAccounts retrieves Anchored Global Accounts.
//
// Endpoint: GET /globalAccounts
// Documentation: https://docs.hyblockcapital.com/anchored-global-accounts
//
// Deprecated: Hyblock deprecates GET /anchoredGlobalAccounts. This compatibility method calls the documented replacement GET /globalAccounts; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredGlobalAccounts(ctx context.Context, params AnchoredGlobalAccountsParams) (*GlobalAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalAccountsResponse
	if err := c.getJSON(ctx, "/globalAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredTopTraderAccounts retrieves Anchored Top Trader Accounts.
//
// Endpoint: GET /topTraderAccounts
// Documentation: https://docs.hyblockcapital.com/anchored-top-trader-accounts
//
// Deprecated: Hyblock deprecates GET /anchoredTopTraderAccounts. This compatibility method calls the documented replacement GET /topTraderAccounts; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredTopTraderAccounts(ctx context.Context, params AnchoredTopTraderAccountsParams) (*TopTraderAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderAccountsResponse
	if err := c.getJSON(ctx, "/topTraderAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredTopTraderPositions retrieves Anchored Top Trader Positions.
//
// Endpoint: GET /topTraderPositions
// Documentation: https://docs.hyblockcapital.com/anchored-top-trader-positions
//
// Deprecated: Hyblock deprecates GET /anchoredTopTraderPositions. This compatibility method calls the documented replacement GET /topTraderPositions; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredTopTraderPositions(ctx context.Context, params AnchoredTopTraderPositionsParams) (*TopTraderPositionsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderPositionsResponse
	if err := c.getJSON(ctx, "/topTraderPositions", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AnchoredWhaleRetailDelta retrieves Anchored Whale Retail Delta.
//
// Endpoint: GET /whaleRetailDelta
// Documentation: https://docs.hyblockcapital.com/anchored-whale-retail-delta
//
// Deprecated: Hyblock deprecates GET /anchoredWhaleRetailDelta. This compatibility method calls the documented replacement GET /whaleRetailDelta; set AdvanceFilter to anchor_1h, anchor_4h, or anchor_1d.
func (c *Client) AnchoredWhaleRetailDelta(ctx context.Context, params AnchoredWhaleRetailDeltaParams) (*WhaleRetailDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WhaleRetailDeltaResponse
	if err := c.getJSON(ctx, "/whaleRetailDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalAccounts retrieves Global Accounts.
//
// Endpoint: GET /globalAccounts
// Documentation: https://docs.hyblockcapital.com/global-accounts
func (c *Client) GlobalAccounts(ctx context.Context, params GlobalAccountsParams) (*GlobalAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalAccountsResponse
	if err := c.getJSON(ctx, "/globalAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NetLongShort retrieves Net Long Short.
//
// Endpoint: GET /netLongShort
// Documentation: https://docs.hyblockcapital.com/net-long-short
func (c *Client) NetLongShort(ctx context.Context, params NetLongShortParams) (*NetLongShortResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortResponse
	if err := c.getJSON(ctx, "/netLongShort", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// NetLongShortDelta retrieves Net Long Short Delta.
//
// Endpoint: GET /netLongShortDelta
// Documentation: https://docs.hyblockcapital.com/net-long-short-delta
func (c *Client) NetLongShortDelta(ctx context.Context, params NetLongShortDeltaParams) (*NetLongShortDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortDeltaResponse
	if err := c.getJSON(ctx, "/netLongShortDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderAccounts retrieves Top Trader Accounts.
//
// Endpoint: GET /topTraderAccounts
// Documentation: https://docs.hyblockcapital.com/top-trader-accounts
func (c *Client) TopTraderAccounts(ctx context.Context, params TopTraderAccountsParams) (*TopTraderAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderAccountsResponse
	if err := c.getJSON(ctx, "/topTraderAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TopTraderPositions retrieves Top Trader Positions.
//
// Endpoint: GET /topTraderPositions
// Documentation: https://docs.hyblockcapital.com/top-trader-positions
func (c *Client) TopTraderPositions(ctx context.Context, params TopTraderPositionsParams) (*TopTraderPositionsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderPositionsResponse
	if err := c.getJSON(ctx, "/topTraderPositions", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TraderSentimentGap retrieves Trader Sentiment Gap.
//
// Endpoint: GET /traderSentimentGap
// Documentation: https://docs.hyblockcapital.com/trader-sentiment-gap
func (c *Client) TraderSentimentGap(ctx context.Context, params TraderSentimentGapParams) (*TraderSentimentGapResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TraderSentimentGapResponse
	if err := c.getJSON(ctx, "/traderSentimentGap", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TrueRetailLongShort retrieves True Retail Long Short.
//
// Endpoint: GET /trueRetailLongShort
// Documentation: https://docs.hyblockcapital.com/true-retail-long-short
func (c *Client) TrueRetailLongShort(ctx context.Context, params TrueRetailLongShortParams) (*TrueRetailLongShortResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TrueRetailLongShortResponse
	if err := c.getJSON(ctx, "/trueRetailLongShort", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WhalePositionDominance retrieves Whale Position Dominance.
//
// Endpoint: GET /whalePositionDominance
// Documentation: https://docs.hyblockcapital.com/whale-position-dominance
func (c *Client) WhalePositionDominance(ctx context.Context, params WhalePositionDominanceParams) (*WhalePositionDominanceResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WhalePositionDominanceResponse
	if err := c.getJSON(ctx, "/whalePositionDominance", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WhaleRetailDelta retrieves Whale Retail Delta.
//
// Endpoint: GET /whaleRetailDelta
// Documentation: https://docs.hyblockcapital.com/whale-retail-delta
func (c *Client) WhaleRetailDelta(ctx context.Context, params WhaleRetailDeltaParams) (*WhaleRetailDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WhaleRetailDeltaResponse
	if err := c.getJSON(ctx, "/whaleRetailDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
