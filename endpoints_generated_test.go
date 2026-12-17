// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type endpointTestCall struct {
	name string
	call func() error
}

func endpointTestCalls(client *Client, ctx context.Context) []endpointTestCall {
	return []endpointTestCall{
		{"AnchoredCLS", func() error {
			_, err := client.AnchoredCLS(ctx, AnchoredCLSParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredCLSD", func() error {
			_, err := client.AnchoredCLSD(ctx, AnchoredCLSDParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredCVD", func() error {
			_, err := client.AnchoredCVD(ctx, AnchoredCVDParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredGlobalAccounts", func() error {
			_, err := client.AnchoredGlobalAccounts(ctx, AnchoredGlobalAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredLiquidationLevelsCount", func() error {
			_, err := client.AnchoredLiquidationLevelsCount(ctx, AnchoredLiquidationLevelsCountParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredLiquidationLevelsSize", func() error {
			_, err := client.AnchoredLiquidationLevelsSize(ctx, AnchoredLiquidationLevelsSizeParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredOIDelta", func() error {
			_, err := client.AnchoredOIDelta(ctx, AnchoredOIDeltaParams{Coin: "BTC", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredTopTraderAccounts", func() error {
			_, err := client.AnchoredTopTraderAccounts(ctx, AnchoredTopTraderAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredTopTraderPositions", func() error {
			_, err := client.AnchoredTopTraderPositions(ctx, AnchoredTopTraderPositionsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AnchoredWhaleRetailDelta", func() error {
			_, err := client.AnchoredWhaleRetailDelta(ctx, AnchoredWhaleRetailDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h, AdvanceFilter: Ptr(AdvanceFilterAnchor1d)})
			return err
		}},
		{"AsksIncreaseDecrease", func() error {
			_, err := client.AsksIncreaseDecrease(ctx, AsksIncreaseDecreaseParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BestBidAsk", func() error {
			_, err := client.BestBidAsk(ctx, BestBidAskParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidAsk", func() error {
			_, err := client.BidAsk(ctx, BidAskParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidAskDelta", func() error {
			_, err := client.BidAskDelta(ctx, BidAskDeltaParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidAskRatio", func() error {
			_, err := client.BidAskRatio(ctx, BidAskRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidAskRatioDiff", func() error {
			_, err := client.BidAskRatioDiff(ctx, BidAskRatioDiffParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidsAskSpread", func() error {
			_, err := client.BidsAskSpread(ctx, BidsAskSpreadParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BidsIncreaseDecrease", func() error {
			_, err := client.BidsIncreaseDecrease(ctx, BidsIncreaseDecreaseParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BotTracker", func() error {
			_, err := client.BotTracker(ctx, BotTrackerParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BuySellTradeCountRatio", func() error {
			_, err := client.BuySellTradeCountRatio(ctx, BuySellTradeCountRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"BuyVolume", func() error {
			_, err := client.BuyVolume(ctx, BuyVolumeParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"Bvol", func() error {
			_, err := client.Bvol(ctx, BvolParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"Catalog", func() error { _, err := client.Catalog(ctx, CatalogParams{}); return err }},
		{"CombinedBook", func() error {
			_, err := client.CombinedBook(ctx, CombinedBookParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"CumulativeLiqLevel", func() error {
			_, err := client.CumulativeLiqLevel(ctx, CumulativeLiqLevelParams{Coin: "BTC", Exchange: "binance_perp_stable"})
			return err
		}},
		{"DataAvailability", func() error {
			_, err := client.DataAvailability(ctx, DataAvailabilityParams{EndpointName: "klines"})
			return err
		}},
		{"Dvol", func() error {
			_, err := client.Dvol(ctx, DvolParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"EndpointInfo", func() error {
			_, err := client.EndpointInfo(ctx, EndpointInfoParams{EndpointName: "klines"})
			return err
		}},
		{"ExchangePremium", func() error {
			_, err := client.ExchangePremium(ctx, ExchangePremiumParams{Coin: "BTC", Exchange1: "binance_perp_stable", Exchange2: "bybit_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"FearAndGreedIndex", func() error {
			_, err := client.FearAndGreedIndex(ctx, FearAndGreedIndexParams{Timeframe: Timeframe1h})
			return err
		}},
		{"FundingRate", func() error {
			_, err := client.FundingRate(ctx, FundingRateParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalAccounts", func() error {
			_, err := client.GlobalAccounts(ctx, GlobalAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalAsksIncreaseDecrease", func() error {
			_, err := client.GlobalAsksIncreaseDecrease(ctx, GlobalAsksIncreaseDecreaseParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBidAsk", func() error {
			_, err := client.GlobalBidAsk(ctx, GlobalBidAskParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBidAskDelta", func() error {
			_, err := client.GlobalBidAskDelta(ctx, GlobalBidAskDeltaParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBidAskRatio", func() error {
			_, err := client.GlobalBidAskRatio(ctx, GlobalBidAskRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBidAskRatioIncreaseDecrease", func() error {
			_, err := client.GlobalBidAskRatioIncreaseDecrease(ctx, GlobalBidAskRatioIncreaseDecreaseParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBidsIncreaseDecrease", func() error {
			_, err := client.GlobalBidsIncreaseDecrease(ctx, GlobalBidsIncreaseDecreaseParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBotTracker", func() error {
			_, err := client.GlobalBotTracker(ctx, GlobalBotTrackerParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBuySellTradeCountRatio", func() error {
			_, err := client.GlobalBuySellTradeCountRatio(ctx, GlobalBuySellTradeCountRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalBuyVolume", func() error {
			_, err := client.GlobalBuyVolume(ctx, GlobalBuyVolumeParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalCombinedBook", func() error {
			_, err := client.GlobalCombinedBook(ctx, GlobalCombinedBookParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalFundingRate", func() error {
			_, err := client.GlobalFundingRate(ctx, GlobalFundingRateParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalGlobalAccounts", func() error {
			_, err := client.GlobalGlobalAccounts(ctx, GlobalGlobalAccountsParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalLimitOrderAverageSize", func() error {
			_, err := client.GlobalLimitOrderAverageSize(ctx, GlobalLimitOrderAverageSizeParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalLimitOrderCount", func() error {
			_, err := client.GlobalLimitOrderCount(ctx, GlobalLimitOrderCountParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalLimitOrderCountRatio", func() error {
			_, err := client.GlobalLimitOrderCountRatio(ctx, GlobalLimitOrderCountRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalLiquidationCount", func() error {
			_, err := client.GlobalLiquidationCount(ctx, GlobalLiquidationCountParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalLiquidationSize", func() error {
			_, err := client.GlobalLiquidationSize(ctx, GlobalLiquidationSizeParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalMarketImbalanceIndex", func() error {
			_, err := client.GlobalMarketImbalanceIndex(ctx, GlobalMarketImbalanceIndexParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalMarketOrderAverageSize", func() error {
			_, err := client.GlobalMarketOrderAverageSize(ctx, GlobalMarketOrderAverageSizeParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalMarketOrderCount", func() error {
			_, err := client.GlobalMarketOrderCount(ctx, GlobalMarketOrderCountParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalMarketOrderCountRatio", func() error {
			_, err := client.GlobalMarketOrderCountRatio(ctx, GlobalMarketOrderCountRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalNetLongShort", func() error {
			_, err := client.GlobalNetLongShort(ctx, GlobalNetLongShortParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalNetLongShortDelta", func() error {
			_, err := client.GlobalNetLongShortDelta(ctx, GlobalNetLongShortDeltaParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalOpenInterestDelta", func() error {
			_, err := client.GlobalOpenInterestDelta(ctx, GlobalOpenInterestDeltaParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalParticipationRatio", func() error {
			_, err := client.GlobalParticipationRatio(ctx, GlobalParticipationRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalSellVolume", func() error {
			_, err := client.GlobalSellVolume(ctx, GlobalSellVolumeParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalStopLossSize", func() error {
			_, err := client.GlobalStopLossSize(ctx, GlobalStopLossSizeParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTakeProfitSize", func() error {
			_, err := client.GlobalTakeProfitSize(ctx, GlobalTakeProfitSizeParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTopTraderAccounts", func() error {
			_, err := client.GlobalTopTraderAccounts(ctx, GlobalTopTraderAccountsParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTopTraderPositions", func() error {
			_, err := client.GlobalTopTraderPositions(ctx, GlobalTopTraderPositionsParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTradeCount", func() error {
			_, err := client.GlobalTradeCount(ctx, GlobalTradeCountParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTraderSentimentGap", func() error {
			_, err := client.GlobalTraderSentimentGap(ctx, GlobalTraderSentimentGapParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTransferOfContracts", func() error {
			_, err := client.GlobalTransferOfContracts(ctx, GlobalTransferOfContractsParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalTrueRetailLongShort", func() error {
			_, err := client.GlobalTrueRetailLongShort(ctx, GlobalTrueRetailLongShortParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalVolumeDelta", func() error {
			_, err := client.GlobalVolumeDelta(ctx, GlobalVolumeDeltaParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalVolumeRatio", func() error {
			_, err := client.GlobalVolumeRatio(ctx, GlobalVolumeRatioParams{Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalWhalePositionDominance", func() error {
			_, err := client.GlobalWhalePositionDominance(ctx, GlobalWhalePositionDominanceParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"GlobalWhaleRetailDelta", func() error {
			_, err := client.GlobalWhaleRetailDelta(ctx, GlobalWhaleRetailDeltaParams{Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"Kline", func() error {
			_, err := client.Kline(ctx, KlineParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"LeaderboardNotionalProfit", func() error {
			_, err := client.LeaderboardNotionalProfit(ctx, LeaderboardNotionalProfitParams{})
			return err
		}},
		{"LeaderboardROEProfit", func() error { _, err := client.LeaderboardROEProfit(ctx, LeaderboardROEProfitParams{}); return err }},
		{"LimitOrderAverageSize", func() error {
			_, err := client.LimitOrderAverageSize(ctx, LimitOrderAverageSizeParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"LimitOrderCount", func() error {
			_, err := client.LimitOrderCount(ctx, LimitOrderCountParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"LimitOrderCountRatio", func() error {
			_, err := client.LimitOrderCountRatio(ctx, LimitOrderCountRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"Liquidation", func() error {
			_, err := client.Liquidation(ctx, LiquidationParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"LiquidationHeatmap", func() error {
			_, err := client.LiquidationHeatmap(ctx, LiquidationHeatmapParams{Coin: "BTC"})
			return err
		}},
		{"LiquidationLevels", func() error {
			_, err := client.LiquidationLevels(ctx, LiquidationLevelsParams{Coin: "BTC", Exchange: "binance_perp_stable"})
			return err
		}},
		{"LiquidationLevelsCount", func() error {
			_, err := client.LiquidationLevelsCount(ctx, LiquidationLevelsCountParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"LiquidationLevelsSize", func() error {
			_, err := client.LiquidationLevelsSize(ctx, LiquidationLevelsSizeParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"LiquidationLevelsTradingView", func() error {
			_, err := client.LiquidationLevelsTradingView(ctx, LiquidationLevelsTradingViewParams{Coin: "BTC", Exchange: "binance_perp_stable"})
			return err
		}},
		{"MarginLendingRatio", func() error {
			_, err := client.MarginLendingRatio(ctx, MarginLendingRatioParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"MarketImbalanceIndex", func() error {
			_, err := client.MarketImbalanceIndex(ctx, MarketImbalanceIndexParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"MarketOrderAverageSize", func() error {
			_, err := client.MarketOrderAverageSize(ctx, MarketOrderAverageSizeParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"MarketOrderCount", func() error {
			_, err := client.MarketOrderCount(ctx, MarketOrderCountParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"MarketOrderCountRatio", func() error {
			_, err := client.MarketOrderCountRatio(ctx, MarketOrderCountRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"NetLongShort", func() error {
			_, err := client.NetLongShort(ctx, NetLongShortParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"NetLongShortDelta", func() error {
			_, err := client.NetLongShortDelta(ctx, NetLongShortDeltaParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"NetPositionsHeatmapData", func() error {
			_, err := client.NetPositionsHeatmapData(ctx, NetPositionsHeatmapDataParams{Coin: "BTC", Exchange: "binance_perp_stable", GraphType: "netLongs"})
			return err
		}},
		{"OpenInterest", func() error {
			_, err := client.OpenInterest(ctx, OpenInterestParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"OpenInterestDelta", func() error {
			_, err := client.OpenInterestDelta(ctx, OpenInterestDeltaParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"ParticipationRatio", func() error {
			_, err := client.ParticipationRatio(ctx, ParticipationRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"Ping", func() error { _, err := client.Ping(ctx); return err }},
		{"PreviousDayLevel", func() error {
			_, err := client.PreviousDayLevel(ctx, PreviousDayLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"PreviousMonthLevel", func() error {
			_, err := client.PreviousMonthLevel(ctx, PreviousMonthLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"PreviousWeekLevel", func() error {
			_, err := client.PreviousWeekLevel(ctx, PreviousWeekLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"ProfilesToolData", func() error {
			_, err := client.ProfilesToolData(ctx, ProfilesToolDataParams{Coin: "BTC", Exchange: "binance_perp_stable", ProfileType: "netLongs"})
			return err
		}},
		{"SellVolume", func() error {
			_, err := client.SellVolume(ctx, SellVolumeParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"Slippage", func() error {
			_, err := client.Slippage(ctx, SlippageParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"SqueezeIntensity", func() error {
			_, err := client.SqueezeIntensity(ctx, SqueezeIntensityParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"StablecoinPremiumP2P", func() error {
			_, err := client.StablecoinPremiumP2P(ctx, StablecoinPremiumP2PParams{Timeframe: Timeframe1h})
			return err
		}},
		{"StopLossSize", func() error {
			_, err := client.StopLossSize(ctx, StopLossSizeParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"StopLossSpread", func() error {
			_, err := client.StopLossSpread(ctx, StopLossSpreadParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TakeProfitSize", func() error {
			_, err := client.TakeProfitSize(ctx, TakeProfitSizeParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TakeProfitSpread", func() error {
			_, err := client.TakeProfitSpread(ctx, TakeProfitSpreadParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderAccounts", func() error {
			_, err := client.TopTraderAccounts(ctx, TopTraderAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderAverageLeverageDelta", func() error {
			_, err := client.TopTraderAverageLeverageDelta(ctx, TopTraderAverageLeverageDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderAverageLeverageUsed", func() error {
			_, err := client.TopTraderAverageLeverageUsed(ctx, TopTraderAverageLeverageUsedParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderMarginUsed", func() error {
			_, err := client.TopTraderMarginUsed(ctx, TopTraderMarginUsedParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderMarginUsedDelta", func() error {
			_, err := client.TopTraderMarginUsedDelta(ctx, TopTraderMarginUsedDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TopTraderPositions", func() error {
			_, err := client.TopTraderPositions(ctx, TopTraderPositionsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TradeCount", func() error {
			_, err := client.TradeCount(ctx, TradeCountParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"TraderSentimentGap", func() error {
			_, err := client.TraderSentimentGap(ctx, TraderSentimentGapParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"TransferOfContracts", func() error {
			_, err := client.TransferOfContracts(ctx, TransferOfContractsParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"TrueRetailLongShort", func() error {
			_, err := client.TrueRetailLongShort(ctx, TrueRetailLongShortParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"Twitter", func() error { _, err := client.Twitter(ctx, TwitterParams{Timeframe: Timeframe1h}); return err }},
		{"UserBotRatio", func() error { _, err := client.UserBotRatio(ctx, UserBotRatioParams{}); return err }},
		{"VolumeDelta", func() error {
			_, err := client.VolumeDelta(ctx, VolumeDeltaParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"VolumeRatio", func() error {
			_, err := client.VolumeRatio(ctx, VolumeRatioParams{Coin: "BTC", Timeframe: Timeframe1h})
			return err
		}},
		{"WBTCMintBurn", func() error {
			_, err := client.WBTCMintBurn(ctx, WBTCMintBurnParams{Timeframe: Timeframe1h})
			return err
		}},
		{"WhalePositionDominance", func() error {
			_, err := client.WhalePositionDominance(ctx, WhalePositionDominanceParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
		{"WhaleRetailDelta", func() error {
			_, err := client.WhaleRetailDelta(ctx, WhaleRetailDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: Timeframe1h})
			return err
		}},
	}
}

func TestEndpointCoverage(t *testing.T) {
	var mu sync.Mutex
	seen := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":{"error_code":"UNAUTHORIZED","message":"missing key"}}`))
			return
		}
		if r.Header.Get("User-Agent") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		seen[r.URL.Path]++
		mu.Unlock()
		if r.URL.Path == "/ping" {
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("success"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/catalog":
			_, _ = w.Write([]byte(`{"data":{"binance_perp_stable":["BTC","ETH"]}}`))
		case "/endpointInfo":
			_, _ = w.Write([]byte(`{"data":{"endpointName":"klines","path":"/klines","category":true,"categories":["Orderflow"],"exchanges":["binance_perp_stable"],"marketTypes":["all"],"multiExchange":true,"parameters":[]}}`))
		case "/profilesTool":
			_, _ = w.Write([]byte(`{"data":{"currentPrice":65000,"data":[],"startDate":1700000000,"endDate":1700086400},"metadata":{"exchanges":["binance_perp_stable"],"unsupportedExchanges":[]}}`))
		default:
			_, _ = w.Write([]byte(`{"data":[],"metadata":{"exchanges":["binance_perp_stable"],"unsupportedExchanges":[]}}`))
		}
	}))
	defer server.Close()

	client, err := NewClient("test-key", WithBaseURL(server.URL), WithRateLimit(0, 0), WithRetry(1, time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tests := endpointTestCalls(client, ctx)
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); err != nil {
				t.Fatalf("call failed: %v", err)
			}
		})
	}

	for _, path := range []string{
		"/asksIncreaseDecrease",
		"/averageLeverageDelta",
		"/averageLeverageUsed",
		"/bestBidAsk",
		"/bidAsk",
		"/bidAskDelta",
		"/bidAskRatio",
		"/bidAskRatioDiff",
		"/bidsAskSpread",
		"/bidsIncreaseDecrease",
		"/botTracker",
		"/buySellTradeCountRatio",
		"/buyVolume",
		"/bvol",
		"/catalog",
		"/combinedBook",
		"/cumulativeLiqLevel",
		"/dataAvailability",
		"/dvol",
		"/endpointInfo",
		"/exchangePremium",
		"/fearAndGreed",
		"/fundingRate",
		"/globalAccounts",
		"/globalAsksIncreaseDecrease",
		"/globalBidAsk",
		"/globalBidAskDelta",
		"/globalBidAskRatio",
		"/globalBidAskRatioIncreaseDecrease",
		"/globalBidsIncreaseDecrease",
		"/globalBotTracker",
		"/globalBuySellTradeCountRatio",
		"/globalBuyVolume",
		"/globalCombinedBook",
		"/globalFundingRate",
		"/globalGlobalAccounts",
		"/globalLimitOrderAverageSize",
		"/globalLimitOrderCount",
		"/globalLimitOrderCountRatio",
		"/globalLiquidationCount",
		"/globalLiquidationSize",
		"/globalMarketImbalanceIndex",
		"/globalMarketOrderAverageSize",
		"/globalMarketOrderCount",
		"/globalMarketOrderCountRatio",
		"/globalNetLongShort",
		"/globalNetLongShortDelta",
		"/globalOpenInterestDelta",
		"/globalParticipationRatio",
		"/globalSellVolume",
		"/globalStopLossSize",
		"/globalTakeProfitSize",
		"/globalTopTraderAccounts",
		"/globalTopTraderPositions",
		"/globalTradeCount",
		"/globalTraderSentimentGap",
		"/globalTransferOfContracts",
		"/globalTrueRetailLongShort",
		"/globalVolumeDelta",
		"/globalVolumeRatio",
		"/globalWhalePositionDominance",
		"/globalWhaleRetailDelta",
		"/klines",
		"/leaderboardNotionalProfit",
		"/leaderboardROEProfit",
		"/limitOrderAverageSize",
		"/limitOrderCount",
		"/limitOrderCountRatio",
		"/liqLevelsCount",
		"/liqLevelsSize",
		"/liquidation",
		"/liquidationHeatmap",
		"/liquidationLevels",
		"/liquidationLevelsTV",
		"/marginLendingRatio",
		"/marketImbalanceIndex",
		"/marketOrderAverageSize",
		"/marketOrderCount",
		"/marketOrderCountRatio",
		"/netLongShort",
		"/netLongShortDelta",
		"/openInterest",
		"/openInterestDelta",
		"/participationRatio",
		"/pdLevels",
		"/ping",
		"/pmLevels",
		"/positionHeatmap",
		"/profilesTool",
		"/pwLevels",
		"/sellVolume",
		"/slippage",
		"/squeezeIntensity",
		"/stablecoinPremiumP2P",
		"/stopLossSize",
		"/stopLossSpread",
		"/takeProfitSize",
		"/takeProfitSpread",
		"/topTraderAccounts",
		"/topTraderMarginUsed",
		"/topTraderMarginUsedDelta",
		"/topTraderPositions",
		"/tradeCount",
		"/traderSentimentGap",
		"/transferOfContracts",
		"/trueRetailLongShort",
		"/twitter",
		"/userBotRatio",
		"/volumeDelta",
		"/volumeRatio",
		"/wbtcMintBurn",
		"/whalePositionDominance",
		"/whaleRetailDelta",
	} {
		mu.Lock()
		count := seen[path]
		mu.Unlock()
		if count == 0 {
			t.Errorf("expected request path %s to be called", path)
		}
	}
}
