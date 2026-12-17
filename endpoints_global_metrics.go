// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Global metrics endpoints aggregated across venues.

// GlobalAsksIncreaseDecrease retrieves Global Asks Increase Decrease.
//
// Endpoint: GET /globalAsksIncreaseDecrease
// Documentation: https://docs.hyblockcapital.com/global-asks-increase-decrease
func (c *Client) GlobalAsksIncreaseDecrease(ctx context.Context, params GlobalAsksIncreaseDecreaseParams) (*GlobalAsksIncreaseDecreaseResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalAsksIncreaseDecreaseResponse
	if err := c.getJSON(ctx, "/globalAsksIncreaseDecrease", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBidAsk retrieves Global Bid Ask.
//
// Endpoint: GET /globalBidAsk
// Documentation: https://docs.hyblockcapital.com/global-bid-ask
func (c *Client) GlobalBidAsk(ctx context.Context, params GlobalBidAskParams) (*GlobalBidAskResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalBidAskResponse
	if err := c.getJSON(ctx, "/globalBidAsk", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBidAskDelta retrieves Global Bid Ask Delta.
//
// Endpoint: GET /globalBidAskDelta
// Documentation: https://docs.hyblockcapital.com/global-bid-ask-delta
func (c *Client) GlobalBidAskDelta(ctx context.Context, params GlobalBidAskDeltaParams) (*GlobalBidAskDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalBidAskDeltaResponse
	if err := c.getJSON(ctx, "/globalBidAskDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBidAskRatio retrieves Global Bid Ask Ratio.
//
// Endpoint: GET /globalBidAskRatio
// Documentation: https://docs.hyblockcapital.com/global-bid-ask-ratio
func (c *Client) GlobalBidAskRatio(ctx context.Context, params GlobalBidAskRatioParams) (*GlobalBidAskRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalBidAskRatioResponse
	if err := c.getJSON(ctx, "/globalBidAskRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBidAskRatioIncreaseDecrease retrieves Global Bid Ask Ratio Inc Dec.
//
// Endpoint: GET /globalBidAskRatioIncreaseDecrease
// Documentation: https://docs.hyblockcapital.com/global-bid-ask-ratio-increase-decrease
func (c *Client) GlobalBidAskRatioIncreaseDecrease(ctx context.Context, params GlobalBidAskRatioIncreaseDecreaseParams) (*GlobalBidAskRatioIncreaseDecreaseResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalBidAskRatioIncreaseDecreaseResponse
	if err := c.getJSON(ctx, "/globalBidAskRatioIncreaseDecrease", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBidsIncreaseDecrease retrieves Global Bids Increase Decrease.
//
// Endpoint: GET /globalBidsIncreaseDecrease
// Documentation: https://docs.hyblockcapital.com/global-bids-increase-decrease
func (c *Client) GlobalBidsIncreaseDecrease(ctx context.Context, params GlobalBidsIncreaseDecreaseParams) (*GlobalBidsIncreaseDecreaseResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalBidsIncreaseDecreaseResponse
	if err := c.getJSON(ctx, "/globalBidsIncreaseDecrease", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBotTracker retrieves Global Bot Tracker.
//
// Endpoint: GET /globalBotTracker
// Documentation: https://docs.hyblockcapital.com/global-bot-tracker
func (c *Client) GlobalBotTracker(ctx context.Context, params GlobalBotTrackerParams) (*BotTrackerResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BotTrackerResponse
	if err := c.getJSON(ctx, "/globalBotTracker", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBuySellTradeCountRatio retrieves Global Buy Sell Trade Count Ratio.
//
// Endpoint: GET /globalBuySellTradeCountRatio
// Documentation: https://docs.hyblockcapital.com/global-buy-sell-trade-count-ratio
func (c *Client) GlobalBuySellTradeCountRatio(ctx context.Context, params GlobalBuySellTradeCountRatioParams) (*BuySellTradeCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BuySellTradeCountRatioResponse
	if err := c.getJSON(ctx, "/globalBuySellTradeCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalBuyVolume retrieves Global Buy Volume.
//
// Endpoint: GET /globalBuyVolume
// Documentation: https://docs.hyblockcapital.com/global-buy-volume
func (c *Client) GlobalBuyVolume(ctx context.Context, params GlobalBuyVolumeParams) (*BuyVolumeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out BuyVolumeResponse
	if err := c.getJSON(ctx, "/globalBuyVolume", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalCombinedBook retrieves Global Combined Book.
//
// Endpoint: GET /globalCombinedBook
// Documentation: https://docs.hyblockcapital.com/global-combined-book
func (c *Client) GlobalCombinedBook(ctx context.Context, params GlobalCombinedBookParams) (*GlobalCombinedBookResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalCombinedBookResponse
	if err := c.getJSON(ctx, "/globalCombinedBook", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalFundingRate retrieves Global Funding Rate.
//
// Endpoint: GET /globalFundingRate
// Documentation: https://docs.hyblockcapital.com/global-funding-rate
func (c *Client) GlobalFundingRate(ctx context.Context, params GlobalFundingRateParams) (*FundingRateResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out FundingRateResponse
	if err := c.getJSON(ctx, "/globalFundingRate", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalGlobalAccounts retrieves Global Global Accounts.
//
// Endpoint: GET /globalGlobalAccounts
// Documentation: https://docs.hyblockcapital.com/global-global-accounts
func (c *Client) GlobalGlobalAccounts(ctx context.Context, params GlobalGlobalAccountsParams) (*GlobalAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalAccountsResponse
	if err := c.getJSON(ctx, "/globalGlobalAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalLimitOrderAverageSize retrieves Global Limit Order Average Size.
//
// Endpoint: GET /globalLimitOrderAverageSize
// Documentation: https://docs.hyblockcapital.com/global-limit-order-average-size
func (c *Client) GlobalLimitOrderAverageSize(ctx context.Context, params GlobalLimitOrderAverageSizeParams) (*LimitOrderAverageSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderAverageSizeResponse
	if err := c.getJSON(ctx, "/globalLimitOrderAverageSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalLimitOrderCount retrieves Global Limit Order Count.
//
// Endpoint: GET /globalLimitOrderCount
// Documentation: https://docs.hyblockcapital.com/global-limit-order-count-43742585e0
func (c *Client) GlobalLimitOrderCount(ctx context.Context, params GlobalLimitOrderCountParams) (*LimitOrderCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderCountResponse
	if err := c.getJSON(ctx, "/globalLimitOrderCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalLimitOrderCountRatio retrieves Global Limit Order Count Ratio.
//
// Endpoint: GET /globalLimitOrderCountRatio
// Documentation: https://docs.hyblockcapital.com/global-limit-order-count-ratio
func (c *Client) GlobalLimitOrderCountRatio(ctx context.Context, params GlobalLimitOrderCountRatioParams) (*LimitOrderCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out LimitOrderCountRatioResponse
	if err := c.getJSON(ctx, "/globalLimitOrderCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalLiquidationCount retrieves Global Liquidation Count.
//
// Endpoint: GET /globalLiquidationCount
// Documentation: https://docs.hyblockcapital.com/global-liquidation-count
func (c *Client) GlobalLiquidationCount(ctx context.Context, params GlobalLiquidationCountParams) (*GlobalLiquidationCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalLiquidationCountResponse
	if err := c.getJSON(ctx, "/globalLiquidationCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalLiquidationSize retrieves Global Liquidation Size.
//
// Endpoint: GET /globalLiquidationSize
// Documentation: https://docs.hyblockcapital.com/global-liquidation-size
func (c *Client) GlobalLiquidationSize(ctx context.Context, params GlobalLiquidationSizeParams) (*GlobalLiquidationSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out GlobalLiquidationSizeResponse
	if err := c.getJSON(ctx, "/globalLiquidationSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalMarketImbalanceIndex retrieves Global Market Imbalance Index.
//
// Endpoint: GET /globalMarketImbalanceIndex
// Documentation: https://docs.hyblockcapital.com/global-market-imbalance-index
func (c *Client) GlobalMarketImbalanceIndex(ctx context.Context, params GlobalMarketImbalanceIndexParams) (*MarketImbalanceIndexResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketImbalanceIndexResponse
	if err := c.getJSON(ctx, "/globalMarketImbalanceIndex", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalMarketOrderAverageSize retrieves Global Market Order Average Size.
//
// Endpoint: GET /globalMarketOrderAverageSize
// Documentation: https://docs.hyblockcapital.com/global-market-order-average-size
func (c *Client) GlobalMarketOrderAverageSize(ctx context.Context, params GlobalMarketOrderAverageSizeParams) (*MarketOrderAverageSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderAverageSizeResponse
	if err := c.getJSON(ctx, "/globalMarketOrderAverageSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalMarketOrderCount retrieves Global Market Order Count.
//
// Endpoint: GET /globalMarketOrderCount
// Documentation: https://docs.hyblockcapital.com/global-market-order-count
func (c *Client) GlobalMarketOrderCount(ctx context.Context, params GlobalMarketOrderCountParams) (*MarketOrderCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderCountResponse
	if err := c.getJSON(ctx, "/globalMarketOrderCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalMarketOrderCountRatio retrieves Global Market Order Count Ratio.
//
// Endpoint: GET /globalMarketOrderCountRatio
// Documentation: https://docs.hyblockcapital.com/global-market-order-count-ratio
func (c *Client) GlobalMarketOrderCountRatio(ctx context.Context, params GlobalMarketOrderCountRatioParams) (*MarketOrderCountRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out MarketOrderCountRatioResponse
	if err := c.getJSON(ctx, "/globalMarketOrderCountRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalNetLongShort retrieves Global Net Long Short.
//
// Endpoint: GET /globalNetLongShort
// Documentation: https://docs.hyblockcapital.com/global-net-long-short
func (c *Client) GlobalNetLongShort(ctx context.Context, params GlobalNetLongShortParams) (*NetLongShortResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortResponse
	if err := c.getJSON(ctx, "/globalNetLongShort", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalNetLongShortDelta retrieves Global Net Long Short Delta.
//
// Endpoint: GET /globalNetLongShortDelta
// Documentation: https://docs.hyblockcapital.com/global-net-long-short-delta-46528066e0
func (c *Client) GlobalNetLongShortDelta(ctx context.Context, params GlobalNetLongShortDeltaParams) (*NetLongShortDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out NetLongShortDeltaResponse
	if err := c.getJSON(ctx, "/globalNetLongShortDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalOpenInterestDelta retrieves Global Open Interest Delta.
//
// Endpoint: GET /globalOpenInterestDelta
// Documentation: https://docs.hyblockcapital.com/global-open-interest-delta
func (c *Client) GlobalOpenInterestDelta(ctx context.Context, params GlobalOpenInterestDeltaParams) (*OpenInterestDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out OpenInterestDeltaResponse
	if err := c.getJSON(ctx, "/globalOpenInterestDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalParticipationRatio retrieves Global Participation Ratio.
//
// Endpoint: GET /globalParticipationRatio
// Documentation: https://docs.hyblockcapital.com/global-participation-ratio
func (c *Client) GlobalParticipationRatio(ctx context.Context, params GlobalParticipationRatioParams) (*ParticipationRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out ParticipationRatioResponse
	if err := c.getJSON(ctx, "/globalParticipationRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalSellVolume retrieves Global Sell Volume.
//
// Endpoint: GET /globalSellVolume
// Documentation: https://docs.hyblockcapital.com/global-sell-volume
func (c *Client) GlobalSellVolume(ctx context.Context, params GlobalSellVolumeParams) (*SellVolumeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out SellVolumeResponse
	if err := c.getJSON(ctx, "/globalSellVolume", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalStopLossSize retrieves Global Stop Loss Size.
//
// Endpoint: GET /globalStopLossSize
// Documentation: https://docs.hyblockcapital.com/global-stop-loss-size-47188386e0
func (c *Client) GlobalStopLossSize(ctx context.Context, params GlobalStopLossSizeParams) (*StopLossSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out StopLossSizeResponse
	if err := c.getJSON(ctx, "/globalStopLossSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTakeProfitSize retrieves Global Take Profit Size.
//
// Endpoint: GET /globalTakeProfitSize
// Documentation: https://docs.hyblockcapital.com/global-take-profit-size-47188387e0
func (c *Client) GlobalTakeProfitSize(ctx context.Context, params GlobalTakeProfitSizeParams) (*TakeProfitSizeResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TakeProfitSizeResponse
	if err := c.getJSON(ctx, "/globalTakeProfitSize", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTopTraderAccounts retrieves Global Top Trader Accounts.
//
// Endpoint: GET /globalTopTraderAccounts
// Documentation: https://docs.hyblockcapital.com/global-top-trader-accounts
func (c *Client) GlobalTopTraderAccounts(ctx context.Context, params GlobalTopTraderAccountsParams) (*TopTraderAccountsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderAccountsResponse
	if err := c.getJSON(ctx, "/globalTopTraderAccounts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTopTraderPositions retrieves Global Top Trader Positions.
//
// Endpoint: GET /globalTopTraderPositions
// Documentation: https://docs.hyblockcapital.com/global-top-trader-positions
func (c *Client) GlobalTopTraderPositions(ctx context.Context, params GlobalTopTraderPositionsParams) (*TopTraderPositionsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TopTraderPositionsResponse
	if err := c.getJSON(ctx, "/globalTopTraderPositions", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTradeCount retrieves Global Trade Count.
//
// Endpoint: GET /globalTradeCount
// Documentation: https://docs.hyblockcapital.com/global-trade-count-47188388e0
func (c *Client) GlobalTradeCount(ctx context.Context, params GlobalTradeCountParams) (*TradeCountResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TradeCountResponse
	if err := c.getJSON(ctx, "/globalTradeCount", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTraderSentimentGap retrieves Global Trader Sentiment Gap.
//
// Endpoint: GET /globalTraderSentimentGap
// Documentation: https://docs.hyblockcapital.com/global-trader-sentiment-gap
func (c *Client) GlobalTraderSentimentGap(ctx context.Context, params GlobalTraderSentimentGapParams) (*TraderSentimentGapResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TraderSentimentGapResponse
	if err := c.getJSON(ctx, "/globalTraderSentimentGap", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTransferOfContracts retrieves Global Transfer Of Contracts.
//
// Endpoint: GET /globalTransferOfContracts
// Documentation: https://docs.hyblockcapital.com/global-transfer-of-contracts
func (c *Client) GlobalTransferOfContracts(ctx context.Context, params GlobalTransferOfContractsParams) (*TransferOfContractsResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TransferOfContractsResponse
	if err := c.getJSON(ctx, "/globalTransferOfContracts", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalTrueRetailLongShort retrieves Global True Retail Long Short.
//
// Endpoint: GET /globalTrueRetailLongShort
// Documentation: https://docs.hyblockcapital.com/global-true-retail-long-short
func (c *Client) GlobalTrueRetailLongShort(ctx context.Context, params GlobalTrueRetailLongShortParams) (*TrueRetailLongShortResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out TrueRetailLongShortResponse
	if err := c.getJSON(ctx, "/globalTrueRetailLongShort", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalVolumeDelta retrieves Global Volume Delta.
//
// Endpoint: GET /globalVolumeDelta
// Documentation: https://docs.hyblockcapital.com/global-volume-delta
func (c *Client) GlobalVolumeDelta(ctx context.Context, params GlobalVolumeDeltaParams) (*VolumeDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out VolumeDeltaResponse
	if err := c.getJSON(ctx, "/globalVolumeDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalVolumeRatio retrieves Global Volume Ratio.
//
// Endpoint: GET /globalVolumeRatio
// Documentation: https://docs.hyblockcapital.com/global-volume-ratio
func (c *Client) GlobalVolumeRatio(ctx context.Context, params GlobalVolumeRatioParams) (*VolumeRatioResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out VolumeRatioResponse
	if err := c.getJSON(ctx, "/globalVolumeRatio", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalWhalePositionDominance retrieves Global Whale Position Dominance.
//
// Endpoint: GET /globalWhalePositionDominance
// Documentation: https://docs.hyblockcapital.com/global-whale-position-dominance
func (c *Client) GlobalWhalePositionDominance(ctx context.Context, params GlobalWhalePositionDominanceParams) (*WhalePositionDominanceResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WhalePositionDominanceResponse
	if err := c.getJSON(ctx, "/globalWhalePositionDominance", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GlobalWhaleRetailDelta retrieves Global Whale Retail Delta.
//
// Endpoint: GET /globalWhaleRetailDelta
// Documentation: https://docs.hyblockcapital.com/global-whale-retail-delta
func (c *Client) GlobalWhaleRetailDelta(ctx context.Context, params GlobalWhaleRetailDeltaParams) (*WhaleRetailDeltaResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out WhaleRetailDeltaResponse
	if err := c.getJSON(ctx, "/globalWhaleRetailDelta", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
