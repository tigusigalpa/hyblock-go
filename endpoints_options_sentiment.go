// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Options, sentiment, and miscellaneous endpoints.

// Bvol retrieves Bvol.
//
// Endpoint: GET /bvol
// Documentation: https://docs.hyblockcapital.com/bvol
func (c *Client) Bvol(ctx context.Context, params BvolParams) (*BvolResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BvolResponse
	if err := c.getJSON(ctx, "/bvol", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Dvol retrieves Dvol.
//
// Endpoint: GET /dvol
// Documentation: https://docs.hyblockcapital.com/dvol
func (c *Client) Dvol(ctx context.Context, params DvolParams) (*DvolResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out DvolResponse
	if err := c.getJSON(ctx, "/dvol", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FearAndGreedIndex retrieves Fear And Greed Index.
//
// Endpoint: GET /fearAndGreed
// Documentation: https://docs.hyblockcapital.com/fear-and-greed-index
func (c *Client) FearAndGreedIndex(ctx context.Context, params FearAndGreedIndexParams) (*FearAndGreedResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out FearAndGreedResponse
	if err := c.getJSON(ctx, "/fearAndGreed", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LeaderboardNotionalProfit retrieves Leaderboard Notional Profit.
//
// Endpoint: GET /leaderboardNotionalProfit
// Documentation: https://docs.hyblockcapital.com/leaderboard-notional-profit-43809283e0
//
// Deprecated: Hyblock reports that this endpoint is decommissioned and returns HTTP 410 Gone.
func (c *Client) LeaderboardNotionalProfit(ctx context.Context, params LeaderboardNotionalProfitParams) (*RawResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out RawResponse
	if err := c.getJSON(ctx, "/leaderboardNotionalProfit", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LeaderboardROEProfit retrieves Leaderboard ROE Profit.
//
// Endpoint: GET /leaderboardROEProfit
// Documentation: https://docs.hyblockcapital.com/leaderboard-roe-profit-43809284e0
//
// Deprecated: Hyblock reports that this endpoint is decommissioned and returns HTTP 410 Gone.
func (c *Client) LeaderboardROEProfit(ctx context.Context, params LeaderboardROEProfitParams) (*RawResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out RawResponse
	if err := c.getJSON(ctx, "/leaderboardROEProfit", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarginLendingRatio retrieves Margin Lending Ratio.
//
// Endpoint: GET /marginLendingRatio
// Documentation: https://docs.hyblockcapital.com/margin-lending-ratio
func (c *Client) MarginLendingRatio(ctx context.Context, params MarginLendingRatioParams) (*MarginLendingRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarginLendingRatioResponse
	if err := c.getJSON(ctx, "/marginLendingRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StablecoinPremiumP2P retrieves Premium P2P.
//
// Endpoint: GET /stablecoinPremiumP2P
// Documentation: https://docs.hyblockcapital.com/premium-p2p
func (c *Client) StablecoinPremiumP2P(ctx context.Context, params StablecoinPremiumP2PParams) (*PremiumP2PResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out PremiumP2PResponse
	if err := c.getJSON(ctx, "/stablecoinPremiumP2P", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Twitter retrieves Twitter.
//
// Endpoint: GET /twitter
// Documentation: https://docs.hyblockcapital.com/twitter
func (c *Client) Twitter(ctx context.Context, params TwitterParams) (*TwitterResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TwitterResponse
	if err := c.getJSON(ctx, "/twitter", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UserBotRatio retrieves User Bot Ratio.
//
// Endpoint: GET /userBotRatio
// Documentation: https://docs.hyblockcapital.com/user-bot-ratio-43809285e0
//
// Deprecated: Hyblock reports that this endpoint is decommissioned and returns HTTP 410 Gone.
func (c *Client) UserBotRatio(ctx context.Context, params UserBotRatioParams) (*RawResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out RawResponse
	if err := c.getJSON(ctx, "/userBotRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WBTCMintBurn retrieves WBTC Mint Burn.
//
// Endpoint: GET /wbtcMintBurn
// Documentation: https://docs.hyblockcapital.com/wbtc-mint-burn
func (c *Client) WBTCMintBurn(ctx context.Context, params WBTCMintBurnParams) (*WBTCMintBurnResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WBTCMintBurnResponse
	if err := c.getJSON(ctx, "/wbtcMintBurn", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
