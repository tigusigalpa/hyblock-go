// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock_test

import (
	"context"

	hyblock "github.com/tigusigalpa/hyblock-go"
)

// exampleAPIClient constructs a client for documentation examples. Examples
// that require network access intentionally have no Output comment, so go test
// compiles them without calling the live API.
func exampleAPIClient() *hyblock.Client {
	client, err := hyblock.NewClient("your-api-key")
	if err != nil {
		panic(err)
	}
	return client
}

// ExampleClient_AnchoredCLS demonstrates the AnchoredCLS endpoint method.
func ExampleClient_AnchoredCLS() {
	client := exampleAPIClient()
	_, err := client.AnchoredCLS(context.Background(), hyblock.AnchoredCLSParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredCLSD demonstrates the AnchoredCLSD endpoint method.
func ExampleClient_AnchoredCLSD() {
	client := exampleAPIClient()
	_, err := client.AnchoredCLSD(context.Background(), hyblock.AnchoredCLSDParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredCVD demonstrates the AnchoredCVD endpoint method.
func ExampleClient_AnchoredCVD() {
	client := exampleAPIClient()
	_, err := client.AnchoredCVD(context.Background(), hyblock.AnchoredCVDParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredGlobalAccounts demonstrates the AnchoredGlobalAccounts endpoint method.
func ExampleClient_AnchoredGlobalAccounts() {
	client := exampleAPIClient()
	_, err := client.AnchoredGlobalAccounts(context.Background(), hyblock.AnchoredGlobalAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredLiquidationLevelsCount demonstrates the AnchoredLiquidationLevelsCount endpoint method.
func ExampleClient_AnchoredLiquidationLevelsCount() {
	client := exampleAPIClient()
	_, err := client.AnchoredLiquidationLevelsCount(context.Background(), hyblock.AnchoredLiquidationLevelsCountParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredLiquidationLevelsSize demonstrates the AnchoredLiquidationLevelsSize endpoint method.
func ExampleClient_AnchoredLiquidationLevelsSize() {
	client := exampleAPIClient()
	_, err := client.AnchoredLiquidationLevelsSize(context.Background(), hyblock.AnchoredLiquidationLevelsSizeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredOIDelta demonstrates the AnchoredOIDelta endpoint method.
func ExampleClient_AnchoredOIDelta() {
	client := exampleAPIClient()
	_, err := client.AnchoredOIDelta(context.Background(), hyblock.AnchoredOIDeltaParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredTopTraderAccounts demonstrates the AnchoredTopTraderAccounts endpoint method.
func ExampleClient_AnchoredTopTraderAccounts() {
	client := exampleAPIClient()
	_, err := client.AnchoredTopTraderAccounts(context.Background(), hyblock.AnchoredTopTraderAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredTopTraderPositions demonstrates the AnchoredTopTraderPositions endpoint method.
func ExampleClient_AnchoredTopTraderPositions() {
	client := exampleAPIClient()
	_, err := client.AnchoredTopTraderPositions(context.Background(), hyblock.AnchoredTopTraderPositionsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AnchoredWhaleRetailDelta demonstrates the AnchoredWhaleRetailDelta endpoint method.
func ExampleClient_AnchoredWhaleRetailDelta() {
	client := exampleAPIClient()
	_, err := client.AnchoredWhaleRetailDelta(context.Background(), hyblock.AnchoredWhaleRetailDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h, AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d)})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_AsksIncreaseDecrease demonstrates the AsksIncreaseDecrease endpoint method.
func ExampleClient_AsksIncreaseDecrease() {
	client := exampleAPIClient()
	_, err := client.AsksIncreaseDecrease(context.Background(), hyblock.AsksIncreaseDecreaseParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BestBidAsk demonstrates the BestBidAsk endpoint method.
func ExampleClient_BestBidAsk() {
	client := exampleAPIClient()
	_, err := client.BestBidAsk(context.Background(), hyblock.BestBidAskParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidAsk demonstrates the BidAsk endpoint method.
func ExampleClient_BidAsk() {
	client := exampleAPIClient()
	_, err := client.BidAsk(context.Background(), hyblock.BidAskParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidAskDelta demonstrates the BidAskDelta endpoint method.
func ExampleClient_BidAskDelta() {
	client := exampleAPIClient()
	_, err := client.BidAskDelta(context.Background(), hyblock.BidAskDeltaParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidAskRatio demonstrates the BidAskRatio endpoint method.
func ExampleClient_BidAskRatio() {
	client := exampleAPIClient()
	_, err := client.BidAskRatio(context.Background(), hyblock.BidAskRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidAskRatioDiff demonstrates the BidAskRatioDiff endpoint method.
func ExampleClient_BidAskRatioDiff() {
	client := exampleAPIClient()
	_, err := client.BidAskRatioDiff(context.Background(), hyblock.BidAskRatioDiffParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidsAskSpread demonstrates the BidsAskSpread endpoint method.
func ExampleClient_BidsAskSpread() {
	client := exampleAPIClient()
	_, err := client.BidsAskSpread(context.Background(), hyblock.BidsAskSpreadParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BidsIncreaseDecrease demonstrates the BidsIncreaseDecrease endpoint method.
func ExampleClient_BidsIncreaseDecrease() {
	client := exampleAPIClient()
	_, err := client.BidsIncreaseDecrease(context.Background(), hyblock.BidsIncreaseDecreaseParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BotTracker demonstrates the BotTracker endpoint method.
func ExampleClient_BotTracker() {
	client := exampleAPIClient()
	_, err := client.BotTracker(context.Background(), hyblock.BotTrackerParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BuySellTradeCountRatio demonstrates the BuySellTradeCountRatio endpoint method.
func ExampleClient_BuySellTradeCountRatio() {
	client := exampleAPIClient()
	_, err := client.BuySellTradeCountRatio(context.Background(), hyblock.BuySellTradeCountRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_BuyVolume demonstrates the BuyVolume endpoint method.
func ExampleClient_BuyVolume() {
	client := exampleAPIClient()
	_, err := client.BuyVolume(context.Background(), hyblock.BuyVolumeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Bvol demonstrates the Bvol endpoint method.
func ExampleClient_Bvol() {
	client := exampleAPIClient()
	_, err := client.Bvol(context.Background(), hyblock.BvolParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_CombinedBook demonstrates the CombinedBook endpoint method.
func ExampleClient_CombinedBook() {
	client := exampleAPIClient()
	_, err := client.CombinedBook(context.Background(), hyblock.CombinedBookParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_CumulativeLiqLevel demonstrates the CumulativeLiqLevel endpoint method.
func ExampleClient_CumulativeLiqLevel() {
	client := exampleAPIClient()
	_, err := client.CumulativeLiqLevel(context.Background(), hyblock.CumulativeLiqLevelParams{Coin: "BTC", Exchange: "binance_perp_stable"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_DataAvailability demonstrates the DataAvailability endpoint method.
func ExampleClient_DataAvailability() {
	client := exampleAPIClient()
	_, err := client.DataAvailability(context.Background(), hyblock.DataAvailabilityParams{EndpointName: "klines"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Dvol demonstrates the Dvol endpoint method.
func ExampleClient_Dvol() {
	client := exampleAPIClient()
	_, err := client.Dvol(context.Background(), hyblock.DvolParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_EndpointInfo demonstrates the EndpointInfo endpoint method.
func ExampleClient_EndpointInfo() {
	client := exampleAPIClient()
	_, err := client.EndpointInfo(context.Background(), hyblock.EndpointInfoParams{EndpointName: "klines"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_ExchangePremium demonstrates the ExchangePremium endpoint method.
func ExampleClient_ExchangePremium() {
	client := exampleAPIClient()
	_, err := client.ExchangePremium(context.Background(), hyblock.ExchangePremiumParams{Coin: "BTC", Exchange1: "binance_perp_stable", Exchange2: "bybit_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_FearAndGreedIndex demonstrates the FearAndGreedIndex endpoint method.
func ExampleClient_FearAndGreedIndex() {
	client := exampleAPIClient()
	_, err := client.FearAndGreedIndex(context.Background(), hyblock.FearAndGreedIndexParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_FundingRate demonstrates the FundingRate endpoint method.
func ExampleClient_FundingRate() {
	client := exampleAPIClient()
	_, err := client.FundingRate(context.Background(), hyblock.FundingRateParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalAccounts demonstrates the GlobalAccounts endpoint method.
func ExampleClient_GlobalAccounts() {
	client := exampleAPIClient()
	_, err := client.GlobalAccounts(context.Background(), hyblock.GlobalAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalAsksIncreaseDecrease demonstrates the GlobalAsksIncreaseDecrease endpoint method.
func ExampleClient_GlobalAsksIncreaseDecrease() {
	client := exampleAPIClient()
	_, err := client.GlobalAsksIncreaseDecrease(context.Background(), hyblock.GlobalAsksIncreaseDecreaseParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBidAsk demonstrates the GlobalBidAsk endpoint method.
func ExampleClient_GlobalBidAsk() {
	client := exampleAPIClient()
	_, err := client.GlobalBidAsk(context.Background(), hyblock.GlobalBidAskParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBidAskDelta demonstrates the GlobalBidAskDelta endpoint method.
func ExampleClient_GlobalBidAskDelta() {
	client := exampleAPIClient()
	_, err := client.GlobalBidAskDelta(context.Background(), hyblock.GlobalBidAskDeltaParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBidAskRatio demonstrates the GlobalBidAskRatio endpoint method.
func ExampleClient_GlobalBidAskRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalBidAskRatio(context.Background(), hyblock.GlobalBidAskRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBidAskRatioIncreaseDecrease demonstrates the GlobalBidAskRatioIncreaseDecrease endpoint method.
func ExampleClient_GlobalBidAskRatioIncreaseDecrease() {
	client := exampleAPIClient()
	_, err := client.GlobalBidAskRatioIncreaseDecrease(context.Background(), hyblock.GlobalBidAskRatioIncreaseDecreaseParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBidsIncreaseDecrease demonstrates the GlobalBidsIncreaseDecrease endpoint method.
func ExampleClient_GlobalBidsIncreaseDecrease() {
	client := exampleAPIClient()
	_, err := client.GlobalBidsIncreaseDecrease(context.Background(), hyblock.GlobalBidsIncreaseDecreaseParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBotTracker demonstrates the GlobalBotTracker endpoint method.
func ExampleClient_GlobalBotTracker() {
	client := exampleAPIClient()
	_, err := client.GlobalBotTracker(context.Background(), hyblock.GlobalBotTrackerParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBuySellTradeCountRatio demonstrates the GlobalBuySellTradeCountRatio endpoint method.
func ExampleClient_GlobalBuySellTradeCountRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalBuySellTradeCountRatio(context.Background(), hyblock.GlobalBuySellTradeCountRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalBuyVolume demonstrates the GlobalBuyVolume endpoint method.
func ExampleClient_GlobalBuyVolume() {
	client := exampleAPIClient()
	_, err := client.GlobalBuyVolume(context.Background(), hyblock.GlobalBuyVolumeParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalCombinedBook demonstrates the GlobalCombinedBook endpoint method.
func ExampleClient_GlobalCombinedBook() {
	client := exampleAPIClient()
	_, err := client.GlobalCombinedBook(context.Background(), hyblock.GlobalCombinedBookParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalFundingRate demonstrates the GlobalFundingRate endpoint method.
func ExampleClient_GlobalFundingRate() {
	client := exampleAPIClient()
	_, err := client.GlobalFundingRate(context.Background(), hyblock.GlobalFundingRateParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalGlobalAccounts demonstrates the GlobalGlobalAccounts endpoint method.
func ExampleClient_GlobalGlobalAccounts() {
	client := exampleAPIClient()
	_, err := client.GlobalGlobalAccounts(context.Background(), hyblock.GlobalGlobalAccountsParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalLimitOrderAverageSize demonstrates the GlobalLimitOrderAverageSize endpoint method.
func ExampleClient_GlobalLimitOrderAverageSize() {
	client := exampleAPIClient()
	_, err := client.GlobalLimitOrderAverageSize(context.Background(), hyblock.GlobalLimitOrderAverageSizeParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalLimitOrderCount demonstrates the GlobalLimitOrderCount endpoint method.
func ExampleClient_GlobalLimitOrderCount() {
	client := exampleAPIClient()
	_, err := client.GlobalLimitOrderCount(context.Background(), hyblock.GlobalLimitOrderCountParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalLimitOrderCountRatio demonstrates the GlobalLimitOrderCountRatio endpoint method.
func ExampleClient_GlobalLimitOrderCountRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalLimitOrderCountRatio(context.Background(), hyblock.GlobalLimitOrderCountRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalLiquidationCount demonstrates the GlobalLiquidationCount endpoint method.
func ExampleClient_GlobalLiquidationCount() {
	client := exampleAPIClient()
	_, err := client.GlobalLiquidationCount(context.Background(), hyblock.GlobalLiquidationCountParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalLiquidationSize demonstrates the GlobalLiquidationSize endpoint method.
func ExampleClient_GlobalLiquidationSize() {
	client := exampleAPIClient()
	_, err := client.GlobalLiquidationSize(context.Background(), hyblock.GlobalLiquidationSizeParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalMarketImbalanceIndex demonstrates the GlobalMarketImbalanceIndex endpoint method.
func ExampleClient_GlobalMarketImbalanceIndex() {
	client := exampleAPIClient()
	_, err := client.GlobalMarketImbalanceIndex(context.Background(), hyblock.GlobalMarketImbalanceIndexParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalMarketOrderAverageSize demonstrates the GlobalMarketOrderAverageSize endpoint method.
func ExampleClient_GlobalMarketOrderAverageSize() {
	client := exampleAPIClient()
	_, err := client.GlobalMarketOrderAverageSize(context.Background(), hyblock.GlobalMarketOrderAverageSizeParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalMarketOrderCount demonstrates the GlobalMarketOrderCount endpoint method.
func ExampleClient_GlobalMarketOrderCount() {
	client := exampleAPIClient()
	_, err := client.GlobalMarketOrderCount(context.Background(), hyblock.GlobalMarketOrderCountParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalMarketOrderCountRatio demonstrates the GlobalMarketOrderCountRatio endpoint method.
func ExampleClient_GlobalMarketOrderCountRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalMarketOrderCountRatio(context.Background(), hyblock.GlobalMarketOrderCountRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalNetLongShort demonstrates the GlobalNetLongShort endpoint method.
func ExampleClient_GlobalNetLongShort() {
	client := exampleAPIClient()
	_, err := client.GlobalNetLongShort(context.Background(), hyblock.GlobalNetLongShortParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalNetLongShortDelta demonstrates the GlobalNetLongShortDelta endpoint method.
func ExampleClient_GlobalNetLongShortDelta() {
	client := exampleAPIClient()
	_, err := client.GlobalNetLongShortDelta(context.Background(), hyblock.GlobalNetLongShortDeltaParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalOpenInterestDelta demonstrates the GlobalOpenInterestDelta endpoint method.
func ExampleClient_GlobalOpenInterestDelta() {
	client := exampleAPIClient()
	_, err := client.GlobalOpenInterestDelta(context.Background(), hyblock.GlobalOpenInterestDeltaParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalParticipationRatio demonstrates the GlobalParticipationRatio endpoint method.
func ExampleClient_GlobalParticipationRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalParticipationRatio(context.Background(), hyblock.GlobalParticipationRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalSellVolume demonstrates the GlobalSellVolume endpoint method.
func ExampleClient_GlobalSellVolume() {
	client := exampleAPIClient()
	_, err := client.GlobalSellVolume(context.Background(), hyblock.GlobalSellVolumeParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalStopLossSize demonstrates the GlobalStopLossSize endpoint method.
func ExampleClient_GlobalStopLossSize() {
	client := exampleAPIClient()
	_, err := client.GlobalStopLossSize(context.Background(), hyblock.GlobalStopLossSizeParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTakeProfitSize demonstrates the GlobalTakeProfitSize endpoint method.
func ExampleClient_GlobalTakeProfitSize() {
	client := exampleAPIClient()
	_, err := client.GlobalTakeProfitSize(context.Background(), hyblock.GlobalTakeProfitSizeParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTopTraderAccounts demonstrates the GlobalTopTraderAccounts endpoint method.
func ExampleClient_GlobalTopTraderAccounts() {
	client := exampleAPIClient()
	_, err := client.GlobalTopTraderAccounts(context.Background(), hyblock.GlobalTopTraderAccountsParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTopTraderPositions demonstrates the GlobalTopTraderPositions endpoint method.
func ExampleClient_GlobalTopTraderPositions() {
	client := exampleAPIClient()
	_, err := client.GlobalTopTraderPositions(context.Background(), hyblock.GlobalTopTraderPositionsParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTradeCount demonstrates the GlobalTradeCount endpoint method.
func ExampleClient_GlobalTradeCount() {
	client := exampleAPIClient()
	_, err := client.GlobalTradeCount(context.Background(), hyblock.GlobalTradeCountParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTraderSentimentGap demonstrates the GlobalTraderSentimentGap endpoint method.
func ExampleClient_GlobalTraderSentimentGap() {
	client := exampleAPIClient()
	_, err := client.GlobalTraderSentimentGap(context.Background(), hyblock.GlobalTraderSentimentGapParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTransferOfContracts demonstrates the GlobalTransferOfContracts endpoint method.
func ExampleClient_GlobalTransferOfContracts() {
	client := exampleAPIClient()
	_, err := client.GlobalTransferOfContracts(context.Background(), hyblock.GlobalTransferOfContractsParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalTrueRetailLongShort demonstrates the GlobalTrueRetailLongShort endpoint method.
func ExampleClient_GlobalTrueRetailLongShort() {
	client := exampleAPIClient()
	_, err := client.GlobalTrueRetailLongShort(context.Background(), hyblock.GlobalTrueRetailLongShortParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalVolumeDelta demonstrates the GlobalVolumeDelta endpoint method.
func ExampleClient_GlobalVolumeDelta() {
	client := exampleAPIClient()
	_, err := client.GlobalVolumeDelta(context.Background(), hyblock.GlobalVolumeDeltaParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalVolumeRatio demonstrates the GlobalVolumeRatio endpoint method.
func ExampleClient_GlobalVolumeRatio() {
	client := exampleAPIClient()
	_, err := client.GlobalVolumeRatio(context.Background(), hyblock.GlobalVolumeRatioParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalWhalePositionDominance demonstrates the GlobalWhalePositionDominance endpoint method.
func ExampleClient_GlobalWhalePositionDominance() {
	client := exampleAPIClient()
	_, err := client.GlobalWhalePositionDominance(context.Background(), hyblock.GlobalWhalePositionDominanceParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_GlobalWhaleRetailDelta demonstrates the GlobalWhaleRetailDelta endpoint method.
func ExampleClient_GlobalWhaleRetailDelta() {
	client := exampleAPIClient()
	_, err := client.GlobalWhaleRetailDelta(context.Background(), hyblock.GlobalWhaleRetailDeltaParams{Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Kline demonstrates the Kline endpoint method.
func ExampleClient_Kline() {
	client := exampleAPIClient()
	_, err := client.Kline(context.Background(), hyblock.KlineParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LeaderboardNotionalProfit demonstrates the LeaderboardNotionalProfit endpoint method.
func ExampleClient_LeaderboardNotionalProfit() {
	client := exampleAPIClient()
	_, err := client.LeaderboardNotionalProfit(context.Background(), hyblock.LeaderboardNotionalProfitParams{})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LimitOrderAverageSize demonstrates the LimitOrderAverageSize endpoint method.
func ExampleClient_LimitOrderAverageSize() {
	client := exampleAPIClient()
	_, err := client.LimitOrderAverageSize(context.Background(), hyblock.LimitOrderAverageSizeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LimitOrderCount demonstrates the LimitOrderCount endpoint method.
func ExampleClient_LimitOrderCount() {
	client := exampleAPIClient()
	_, err := client.LimitOrderCount(context.Background(), hyblock.LimitOrderCountParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LimitOrderCountRatio demonstrates the LimitOrderCountRatio endpoint method.
func ExampleClient_LimitOrderCountRatio() {
	client := exampleAPIClient()
	_, err := client.LimitOrderCountRatio(context.Background(), hyblock.LimitOrderCountRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Liquidation demonstrates the Liquidation endpoint method.
func ExampleClient_Liquidation() {
	client := exampleAPIClient()
	_, err := client.Liquidation(context.Background(), hyblock.LiquidationParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LiquidationHeatmap demonstrates the LiquidationHeatmap endpoint method.
func ExampleClient_LiquidationHeatmap() {
	client := exampleAPIClient()
	_, err := client.LiquidationHeatmap(context.Background(), hyblock.LiquidationHeatmapParams{Coin: "BTC"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LiquidationLevels demonstrates the LiquidationLevels endpoint method.
func ExampleClient_LiquidationLevels() {
	client := exampleAPIClient()
	_, err := client.LiquidationLevels(context.Background(), hyblock.LiquidationLevelsParams{Coin: "BTC", Exchange: "binance_perp_stable"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LiquidationLevelsCount demonstrates the LiquidationLevelsCount endpoint method.
func ExampleClient_LiquidationLevelsCount() {
	client := exampleAPIClient()
	_, err := client.LiquidationLevelsCount(context.Background(), hyblock.LiquidationLevelsCountParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LiquidationLevelsSize demonstrates the LiquidationLevelsSize endpoint method.
func ExampleClient_LiquidationLevelsSize() {
	client := exampleAPIClient()
	_, err := client.LiquidationLevelsSize(context.Background(), hyblock.LiquidationLevelsSizeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LiquidationLevelsTradingView demonstrates the LiquidationLevelsTradingView endpoint method.
func ExampleClient_LiquidationLevelsTradingView() {
	client := exampleAPIClient()
	_, err := client.LiquidationLevelsTradingView(context.Background(), hyblock.LiquidationLevelsTradingViewParams{Coin: "BTC", Exchange: "binance_perp_stable"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_MarginLendingRatio demonstrates the MarginLendingRatio endpoint method.
func ExampleClient_MarginLendingRatio() {
	client := exampleAPIClient()
	_, err := client.MarginLendingRatio(context.Background(), hyblock.MarginLendingRatioParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_MarketImbalanceIndex demonstrates the MarketImbalanceIndex endpoint method.
func ExampleClient_MarketImbalanceIndex() {
	client := exampleAPIClient()
	_, err := client.MarketImbalanceIndex(context.Background(), hyblock.MarketImbalanceIndexParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_MarketOrderAverageSize demonstrates the MarketOrderAverageSize endpoint method.
func ExampleClient_MarketOrderAverageSize() {
	client := exampleAPIClient()
	_, err := client.MarketOrderAverageSize(context.Background(), hyblock.MarketOrderAverageSizeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_MarketOrderCount demonstrates the MarketOrderCount endpoint method.
func ExampleClient_MarketOrderCount() {
	client := exampleAPIClient()
	_, err := client.MarketOrderCount(context.Background(), hyblock.MarketOrderCountParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_MarketOrderCountRatio demonstrates the MarketOrderCountRatio endpoint method.
func ExampleClient_MarketOrderCountRatio() {
	client := exampleAPIClient()
	_, err := client.MarketOrderCountRatio(context.Background(), hyblock.MarketOrderCountRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_NetLongShort demonstrates the NetLongShort endpoint method.
func ExampleClient_NetLongShort() {
	client := exampleAPIClient()
	_, err := client.NetLongShort(context.Background(), hyblock.NetLongShortParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_NetLongShortDelta demonstrates the NetLongShortDelta endpoint method.
func ExampleClient_NetLongShortDelta() {
	client := exampleAPIClient()
	_, err := client.NetLongShortDelta(context.Background(), hyblock.NetLongShortDeltaParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_NetPositionsHeatmapData demonstrates the NetPositionsHeatmapData endpoint method.
func ExampleClient_NetPositionsHeatmapData() {
	client := exampleAPIClient()
	_, err := client.NetPositionsHeatmapData(context.Background(), hyblock.NetPositionsHeatmapDataParams{Coin: "BTC", Exchange: "binance_perp_stable", GraphType: "netLongs"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_OpenInterestDelta demonstrates the OpenInterestDelta endpoint method.
func ExampleClient_OpenInterestDelta() {
	client := exampleAPIClient()
	_, err := client.OpenInterestDelta(context.Background(), hyblock.OpenInterestDeltaParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_ParticipationRatio demonstrates the ParticipationRatio endpoint method.
func ExampleClient_ParticipationRatio() {
	client := exampleAPIClient()
	_, err := client.ParticipationRatio(context.Background(), hyblock.ParticipationRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_PreviousDayLevel demonstrates the PreviousDayLevel endpoint method.
func ExampleClient_PreviousDayLevel() {
	client := exampleAPIClient()
	_, err := client.PreviousDayLevel(context.Background(), hyblock.PreviousDayLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_PreviousMonthLevel demonstrates the PreviousMonthLevel endpoint method.
func ExampleClient_PreviousMonthLevel() {
	client := exampleAPIClient()
	_, err := client.PreviousMonthLevel(context.Background(), hyblock.PreviousMonthLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_PreviousWeekLevel demonstrates the PreviousWeekLevel endpoint method.
func ExampleClient_PreviousWeekLevel() {
	client := exampleAPIClient()
	_, err := client.PreviousWeekLevel(context.Background(), hyblock.PreviousWeekLevelParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_ProfilesToolData demonstrates the ProfilesToolData endpoint method.
func ExampleClient_ProfilesToolData() {
	client := exampleAPIClient()
	_, err := client.ProfilesToolData(context.Background(), hyblock.ProfilesToolDataParams{Coin: "BTC", Exchange: "binance_perp_stable", ProfileType: "netLongs"})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_SellVolume demonstrates the SellVolume endpoint method.
func ExampleClient_SellVolume() {
	client := exampleAPIClient()
	_, err := client.SellVolume(context.Background(), hyblock.SellVolumeParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Slippage demonstrates the Slippage endpoint method.
func ExampleClient_Slippage() {
	client := exampleAPIClient()
	_, err := client.Slippage(context.Background(), hyblock.SlippageParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_SqueezeIntensity demonstrates the SqueezeIntensity endpoint method.
func ExampleClient_SqueezeIntensity() {
	client := exampleAPIClient()
	_, err := client.SqueezeIntensity(context.Background(), hyblock.SqueezeIntensityParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_StablecoinPremiumP2P demonstrates the StablecoinPremiumP2P endpoint method.
func ExampleClient_StablecoinPremiumP2P() {
	client := exampleAPIClient()
	_, err := client.StablecoinPremiumP2P(context.Background(), hyblock.StablecoinPremiumP2PParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_StopLossSize demonstrates the StopLossSize endpoint method.
func ExampleClient_StopLossSize() {
	client := exampleAPIClient()
	_, err := client.StopLossSize(context.Background(), hyblock.StopLossSizeParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_StopLossSpread demonstrates the StopLossSpread endpoint method.
func ExampleClient_StopLossSpread() {
	client := exampleAPIClient()
	_, err := client.StopLossSpread(context.Background(), hyblock.StopLossSpreadParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TakeProfitSize demonstrates the TakeProfitSize endpoint method.
func ExampleClient_TakeProfitSize() {
	client := exampleAPIClient()
	_, err := client.TakeProfitSize(context.Background(), hyblock.TakeProfitSizeParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TakeProfitSpread demonstrates the TakeProfitSpread endpoint method.
func ExampleClient_TakeProfitSpread() {
	client := exampleAPIClient()
	_, err := client.TakeProfitSpread(context.Background(), hyblock.TakeProfitSpreadParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderAccounts demonstrates the TopTraderAccounts endpoint method.
func ExampleClient_TopTraderAccounts() {
	client := exampleAPIClient()
	_, err := client.TopTraderAccounts(context.Background(), hyblock.TopTraderAccountsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderAverageLeverageDelta demonstrates the TopTraderAverageLeverageDelta endpoint method.
func ExampleClient_TopTraderAverageLeverageDelta() {
	client := exampleAPIClient()
	_, err := client.TopTraderAverageLeverageDelta(context.Background(), hyblock.TopTraderAverageLeverageDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderAverageLeverageUsed demonstrates the TopTraderAverageLeverageUsed endpoint method.
func ExampleClient_TopTraderAverageLeverageUsed() {
	client := exampleAPIClient()
	_, err := client.TopTraderAverageLeverageUsed(context.Background(), hyblock.TopTraderAverageLeverageUsedParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderMarginUsed demonstrates the TopTraderMarginUsed endpoint method.
func ExampleClient_TopTraderMarginUsed() {
	client := exampleAPIClient()
	_, err := client.TopTraderMarginUsed(context.Background(), hyblock.TopTraderMarginUsedParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderMarginUsedDelta demonstrates the TopTraderMarginUsedDelta endpoint method.
func ExampleClient_TopTraderMarginUsedDelta() {
	client := exampleAPIClient()
	_, err := client.TopTraderMarginUsedDelta(context.Background(), hyblock.TopTraderMarginUsedDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TopTraderPositions demonstrates the TopTraderPositions endpoint method.
func ExampleClient_TopTraderPositions() {
	client := exampleAPIClient()
	_, err := client.TopTraderPositions(context.Background(), hyblock.TopTraderPositionsParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TradeCount demonstrates the TradeCount endpoint method.
func ExampleClient_TradeCount() {
	client := exampleAPIClient()
	_, err := client.TradeCount(context.Background(), hyblock.TradeCountParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TraderSentimentGap demonstrates the TraderSentimentGap endpoint method.
func ExampleClient_TraderSentimentGap() {
	client := exampleAPIClient()
	_, err := client.TraderSentimentGap(context.Background(), hyblock.TraderSentimentGapParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TransferOfContracts demonstrates the TransferOfContracts endpoint method.
func ExampleClient_TransferOfContracts() {
	client := exampleAPIClient()
	_, err := client.TransferOfContracts(context.Background(), hyblock.TransferOfContractsParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_TrueRetailLongShort demonstrates the TrueRetailLongShort endpoint method.
func ExampleClient_TrueRetailLongShort() {
	client := exampleAPIClient()
	_, err := client.TrueRetailLongShort(context.Background(), hyblock.TrueRetailLongShortParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_VolumeDelta demonstrates the VolumeDelta endpoint method.
func ExampleClient_VolumeDelta() {
	client := exampleAPIClient()
	_, err := client.VolumeDelta(context.Background(), hyblock.VolumeDeltaParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_VolumeRatio demonstrates the VolumeRatio endpoint method.
func ExampleClient_VolumeRatio() {
	client := exampleAPIClient()
	_, err := client.VolumeRatio(context.Background(), hyblock.VolumeRatioParams{Coin: "BTC", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_WBTCMintBurn demonstrates the WBTCMintBurn endpoint method.
func ExampleClient_WBTCMintBurn() {
	client := exampleAPIClient()
	_, err := client.WBTCMintBurn(context.Background(), hyblock.WBTCMintBurnParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_WhalePositionDominance demonstrates the WhalePositionDominance endpoint method.
func ExampleClient_WhalePositionDominance() {
	client := exampleAPIClient()
	_, err := client.WhalePositionDominance(context.Background(), hyblock.WhalePositionDominanceParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_WhaleRetailDelta demonstrates the WhaleRetailDelta endpoint method.
func ExampleClient_WhaleRetailDelta() {
	client := exampleAPIClient()
	_, err := client.WhaleRetailDelta(context.Background(), hyblock.WhaleRetailDeltaParams{Coin: "BTC", Exchange: "binance_perp_stable", Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Catalog demonstrates the Catalog endpoint method.
func ExampleClient_Catalog() {
	client := exampleAPIClient()
	_, err := client.Catalog(context.Background(), hyblock.CatalogParams{})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_LeaderboardROEProfit demonstrates the LeaderboardROEProfit endpoint method.
func ExampleClient_LeaderboardROEProfit() {
	client := exampleAPIClient()
	_, err := client.LeaderboardROEProfit(context.Background(), hyblock.LeaderboardROEProfitParams{})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_Twitter demonstrates the Twitter endpoint method.
func ExampleClient_Twitter() {
	client := exampleAPIClient()
	_, err := client.Twitter(context.Background(), hyblock.TwitterParams{Timeframe: hyblock.Timeframe1h})
	if err != nil {
		panic(err)
	}
}

// ExampleClient_UserBotRatio demonstrates the UserBotRatio endpoint method.
func ExampleClient_UserBotRatio() {
	client := exampleAPIClient()
	_, err := client.UserBotRatio(context.Background(), hyblock.UserBotRatioParams{})
	if err != nil {
		panic(err)
	}
}
