// Code generated from Hyblock OpenAPI schemas; DO NOT EDIT.

package hyblock

// NetLongShortResponseDataItem is generated from the Hyblock OpenAPI schema.
type NetLongShortResponseDataItem struct {
	// NetLongs is the netLongs field from the API schema.
	NetLongs float64 `json:"netLongs"`
	// NetShorts is the netShorts field from the API schema.
	NetShorts float64 `json:"netShorts"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v NetLongShortResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// NetLongShortResponse is generated from the Hyblock OpenAPI schema.
type NetLongShortResponse struct {
	// Data is the data field from the API schema.
	Data []NetLongShortResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// NetLongShortDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type NetLongShortDeltaResponseDataItem struct {
	// NetLongShortDelta is the netLongShortDelta field from the API schema.
	NetLongShortDelta float64 `json:"netLongShortDelta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v NetLongShortDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// NetLongShortDeltaResponse is generated from the Hyblock OpenAPI schema.
type NetLongShortDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []NetLongShortDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// VolumeDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type VolumeDeltaResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// VolumeDelta is the volumeDelta field from the API schema.
	VolumeDelta float64 `json:"volumeDelta"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v VolumeDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// VolumeDeltaResponse is generated from the Hyblock OpenAPI schema.
type VolumeDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []VolumeDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalAccountsResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalAccountsResponseDataItem struct {
	// LongPct is the longPct field from the API schema.
	LongPct float64 `json:"longPct"`
	// LSRatio is the lsRatio field from the API schema.
	LSRatio float64 `json:"lsRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortPct is the shortPct field from the API schema.
	ShortPct float64 `json:"shortPct"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalAccountsResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalAccountsResponse is generated from the Hyblock OpenAPI schema.
type GlobalAccountsResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalAccountsResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiqLevelsCountResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiqLevelsCountResponseDataItem struct {
	// LiqLevelCountDelta is the liqLevelCountDelta field from the API schema.
	LiqLevelCountDelta int64 `json:"liqLevelCountDelta"`
	// LongLiqLevelCount is the longLiqLevelCount field from the API schema.
	LongLiqLevelCount int64 `json:"longLiqLevelCount"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortLiqLevelCount is the shortLiqLevelCount field from the API schema.
	ShortLiqLevelCount int64 `json:"shortLiqLevelCount"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiqLevelsCountResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LiqLevelsCountResponse is generated from the Hyblock OpenAPI schema.
type LiqLevelsCountResponse struct {
	// Data is the data field from the API schema.
	Data []LiqLevelsCountResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiqLevelsSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiqLevelsSizeResponseDataItem struct {
	// LiqLevelSizeDelta is the liqLevelSizeDelta field from the API schema.
	LiqLevelSizeDelta float64 `json:"liqLevelSizeDelta"`
	// LongLiqLevelSize is the longLiqLevelSize field from the API schema.
	LongLiqLevelSize float64 `json:"longLiqLevelSize"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortLiqLevelSize is the shortLiqLevelSize field from the API schema.
	ShortLiqLevelSize float64 `json:"shortLiqLevelSize"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiqLevelsSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LiqLevelsSizeResponse is generated from the Hyblock OpenAPI schema.
type LiqLevelsSizeResponse struct {
	// Data is the data field from the API schema.
	Data []LiqLevelsSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// OpenInterestDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type OpenInterestDeltaResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// OpenInterestDelta is the openInterestDelta field from the API schema.
	OpenInterestDelta float64 `json:"openInterestDelta"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v OpenInterestDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// OpenInterestDeltaResponse is generated from the Hyblock OpenAPI schema.
type OpenInterestDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []OpenInterestDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderAccountsResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderAccountsResponseDataItem struct {
	// LongPct is the longPct field from the API schema.
	LongPct float64 `json:"longPct"`
	// LSRatio is the lsRatio field from the API schema.
	LSRatio float64 `json:"lsRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortPct is the shortPct field from the API schema.
	ShortPct float64 `json:"shortPct"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderAccountsResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TopTraderAccountsResponse is generated from the Hyblock OpenAPI schema.
type TopTraderAccountsResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderAccountsResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderPositionsResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderPositionsResponseDataItem struct {
	// LongPct is the longPct field from the API schema.
	LongPct float64 `json:"longPct"`
	// LSRatio is the lsRatio field from the API schema.
	LSRatio float64 `json:"lsRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortPct is the shortPct field from the API schema.
	ShortPct float64 `json:"shortPct"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderPositionsResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TopTraderPositionsResponse is generated from the Hyblock OpenAPI schema.
type TopTraderPositionsResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderPositionsResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// WhaleRetailDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type WhaleRetailDeltaResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// WhaleRetailDelta is the whaleRetailDelta field from the API schema.
	WhaleRetailDelta float64 `json:"whaleRetailDelta"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v WhaleRetailDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// WhaleRetailDeltaResponse is generated from the Hyblock OpenAPI schema.
type WhaleRetailDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []WhaleRetailDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// AsksIncreaseDecreaseResponseDataItem is generated from the Hyblock OpenAPI schema.
type AsksIncreaseDecreaseResponseDataItem struct {
	// AsksIncreaseDecrease is the asksIncreaseDecrease field from the API schema.
	AsksIncreaseDecrease float64 `json:"asksIncreaseDecrease"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v AsksIncreaseDecreaseResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// AsksIncreaseDecreaseResponse is generated from the Hyblock OpenAPI schema.
type AsksIncreaseDecreaseResponse struct {
	// Data is the data field from the API schema.
	Data []AsksIncreaseDecreaseResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BestBidAskResponseDataItem is generated from the Hyblock OpenAPI schema.
type BestBidAskResponseDataItem struct {
	// BestAsk is the bestAsk field from the API schema.
	BestAsk float64 `json:"bestAsk"`
	// BestBid is the bestBid field from the API schema.
	BestBid float64 `json:"bestBid"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BestBidAskResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BestBidAskResponse is generated from the Hyblock OpenAPI schema.
type BestBidAskResponse struct {
	// Data is the data field from the API schema.
	Data []BestBidAskResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidAskResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidAskResponseDataItem struct {
	// Ask is the ask field from the API schema.
	Ask float64 `json:"ask"`
	// Bid is the bid field from the API schema.
	Bid float64 `json:"bid"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidAskResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidAskResponse is generated from the Hyblock OpenAPI schema.
type BidAskResponse struct {
	// Data is the data field from the API schema.
	Data []BidAskResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidAskDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidAskDeltaResponseDataItem struct {
	// BidAskDelta is the bidAskDelta field from the API schema.
	BidAskDelta float64 `json:"bidAskDelta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidAskDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidAskDeltaResponse is generated from the Hyblock OpenAPI schema.
type BidAskDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []BidAskDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidAskRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidAskRatioResponseDataItem struct {
	// BidAskRatio is the bidAskRatio field from the API schema.
	BidAskRatio float64 `json:"bidAskRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidAskRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidAskRatioResponse is generated from the Hyblock OpenAPI schema.
type BidAskRatioResponse struct {
	// Data is the data field from the API schema.
	Data []BidAskRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidAskRatioDiffResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidAskRatioDiffResponseDataItem struct {
	// BidAskRatioDiff is the bidAskRatioDiff field from the API schema.
	BidAskRatioDiff float64 `json:"bidAskRatioDiff"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidAskRatioDiffResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidAskRatioDiffResponse is generated from the Hyblock OpenAPI schema.
type BidAskRatioDiffResponse struct {
	// Data is the data field from the API schema.
	Data []BidAskRatioDiffResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidsAskSpreadResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidsAskSpreadResponseDataItem struct {
	// AvgSpread is the avgSpread field from the API schema.
	AvgSpread float64 `json:"avgSpread"`
	// Max is the max field from the API schema.
	Max float64 `json:"max"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidsAskSpreadResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidsAskSpreadResponse is generated from the Hyblock OpenAPI schema.
type BidsAskSpreadResponse struct {
	// Data is the data field from the API schema.
	Data []BidsAskSpreadResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BidsIncreaseDecreaseResponseDataItem is generated from the Hyblock OpenAPI schema.
type BidsIncreaseDecreaseResponseDataItem struct {
	// BidsIncreaseDecrease is the bidsIncreaseDecrease field from the API schema.
	BidsIncreaseDecrease float64 `json:"bidsIncreaseDecrease"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BidsIncreaseDecreaseResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BidsIncreaseDecreaseResponse is generated from the Hyblock OpenAPI schema.
type BidsIncreaseDecreaseResponse struct {
	// Data is the data field from the API schema.
	Data []BidsIncreaseDecreaseResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BotTrackerResponseDataItem is generated from the Hyblock OpenAPI schema.
type BotTrackerResponseDataItem struct {
	// Buy is the buy field from the API schema.
	Buy float64 `json:"buy"`
	// Delta is the delta field from the API schema.
	Delta float64 `json:"delta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Sell is the sell field from the API schema.
	Sell float64 `json:"sell"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BotTrackerResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BotTrackerResponse is generated from the Hyblock OpenAPI schema.
type BotTrackerResponse struct {
	// Data is the data field from the API schema.
	Data []BotTrackerResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BuySellTradeCountRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type BuySellTradeCountRatioResponseDataItem struct {
	// BuySellTradeCountRatio is the buySellTradeCountRatio field from the API schema.
	BuySellTradeCountRatio float64 `json:"buySellTradeCountRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BuySellTradeCountRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BuySellTradeCountRatioResponse is generated from the Hyblock OpenAPI schema.
type BuySellTradeCountRatioResponse struct {
	// Data is the data field from the API schema.
	Data []BuySellTradeCountRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BuyVolumeResponseDataItem is generated from the Hyblock OpenAPI schema.
type BuyVolumeResponseDataItem struct {
	// BuyVolume is the buyVolume field from the API schema.
	BuyVolume float64 `json:"buyVolume"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v BuyVolumeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// BuyVolumeResponse is generated from the Hyblock OpenAPI schema.
type BuyVolumeResponse struct {
	// Data is the data field from the API schema.
	Data []BuyVolumeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// BvolResponse is generated from the Hyblock OpenAPI schema.
type BvolResponse struct {
	// Data is the data field from the API schema.
	Data []Candle `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// CatalogResponse is generated from the Hyblock OpenAPI schema.
type CatalogResponse struct {
	// Data is the data field from the API schema.
	Data map[string][]string `json:"data"`
}

// CombinedBookResponseDataItem is generated from the Hyblock OpenAPI schema.
type CombinedBookResponseDataItem struct {
	// CombinedBook is the combinedBook field from the API schema.
	CombinedBook float64 `json:"combinedBook"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v CombinedBookResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// CombinedBookResponse is generated from the Hyblock OpenAPI schema.
type CombinedBookResponse struct {
	// Data is the data field from the API schema.
	Data []CombinedBookResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// CumulativeLiqLevelResponseDataItem is generated from the Hyblock OpenAPI schema.
type CumulativeLiqLevelResponseDataItem struct {
	// Timestamp is the timestamp field from the API schema.
	Timestamp UnixTime `json:"timestamp"`
	// TotalCountLiquidationDelta is the totalCountLiquidationDelta field from the API schema.
	TotalCountLiquidationDelta int64 `json:"totalCountLiquidationDelta"`
	// TotalLongLiquidationCount is the totalLongLiquidationCount field from the API schema.
	TotalLongLiquidationCount int64 `json:"totalLongLiquidationCount"`
	// TotalLongLiquidationSize is the totalLongLiquidationSize field from the API schema.
	TotalLongLiquidationSize float64 `json:"totalLongLiquidationSize"`
	// TotalShortLiquidationCount is the totalShortLiquidationCount field from the API schema.
	TotalShortLiquidationCount float64 `json:"totalShortLiquidationCount"`
	// TotalShortLiquidationSize is the totalShortLiquidationSize field from the API schema.
	TotalShortLiquidationSize float64 `json:"totalShortLiquidationSize"`
	// TotalSizeLiquidationDelta is the totalSizeLiquidationDelta field from the API schema.
	TotalSizeLiquidationDelta float64 `json:"totalSizeLiquidationDelta"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v CumulativeLiqLevelResponseDataItem) UnixTimestamp() int64 { return v.Timestamp.Unix() }

// CumulativeLiqLevelResponse is generated from the Hyblock OpenAPI schema.
type CumulativeLiqLevelResponse struct {
	// Data is the data field from the API schema.
	Data []CumulativeLiqLevelResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// DataAvailabilityResponseDataItem is generated from the Hyblock OpenAPI schema.
type DataAvailabilityResponseDataItem struct {
	// AvailabilityFrom is the availabilityFrom field from the API schema.
	AvailabilityFrom string `json:"availabilityFrom"`
	// Exchange is the exchange field from the API schema.
	Exchange string `json:"exchange"`
	// Symbol is the symbol field from the API schema.
	Symbol string `json:"symbol"`
}

// DataAvailabilityResponse is generated from the Hyblock OpenAPI schema.
type DataAvailabilityResponse struct {
	// Data is the data field from the API schema.
	Data []DataAvailabilityResponseDataItem `json:"data"`
}

// DvolResponse is generated from the Hyblock OpenAPI schema.
type DvolResponse struct {
	// Data is the data field from the API schema.
	Data []Candle `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// EndpointInfoResponseDataParametersItem is generated from the Hyblock OpenAPI schema.
type EndpointInfoResponseDataParametersItem struct {
	// Default is the default field from the API schema.
	Default string `json:"default"`
	// Description is the description field from the API schema.
	Description string `json:"description"`
	// Enum is the enum field from the API schema.
	Enum []string `json:"enum"`
	// In is the in field from the API schema.
	In string `json:"in"`
	// Name is the name field from the API schema.
	Name string `json:"name"`
	// Required is the required field from the API schema.
	Required bool `json:"required"`
	// Type is the type field from the API schema.
	Type string `json:"type"`
}

// EndpointInfoResponseData is generated from the Hyblock OpenAPI schema.
type EndpointInfoResponseData struct {
	// Categories is the categories field from the API schema.
	Categories []string `json:"categories"`
	// Category is the category field from the API schema.
	Category bool `json:"category"`
	// EndpointName is the endpointName field from the API schema.
	EndpointName string `json:"endpointName"`
	// Exchanges is the exchanges field from the API schema.
	Exchanges []string `json:"exchanges"`
	// MarketTypes is the marketTypes field from the API schema.
	MarketTypes []string `json:"marketTypes"`
	// MultiExchange is the multiExchange field from the API schema.
	MultiExchange bool `json:"multiExchange"`
	// Parameters is the parameters field from the API schema.
	Parameters []EndpointInfoResponseDataParametersItem `json:"parameters"`
	// Path is the path field from the API schema.
	Path string `json:"path"`
}

// EndpointInfoResponse is generated from the Hyblock OpenAPI schema.
type EndpointInfoResponse struct {
	// Data is the data field from the API schema.
	Data EndpointInfoResponseData `json:"data"`
}

// ExchangePremiumResponse is generated from the Hyblock OpenAPI schema.
type ExchangePremiumResponse struct {
	// Data is the data field from the API schema.
	Data []Candle `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// FearAndGreedResponseDataItem is generated from the Hyblock OpenAPI schema.
type FearAndGreedResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Value is the value field from the API schema.
	Value float64 `json:"value"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v FearAndGreedResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// FearAndGreedResponse is generated from the Hyblock OpenAPI schema.
type FearAndGreedResponse struct {
	// Data is the data field from the API schema.
	Data []FearAndGreedResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// FundingRateResponseDataItem is generated from the Hyblock OpenAPI schema.
type FundingRateResponseDataItem struct {
	// FundingRate is the fundingRate field from the API schema.
	FundingRate float64 `json:"fundingRate"`
	// IndicativeFundingRate is the indicativeFundingRate field from the API schema.
	IndicativeFundingRate float64 `json:"indicativeFundingRate"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v FundingRateResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// FundingRateResponse is generated from the Hyblock OpenAPI schema.
type FundingRateResponse struct {
	// Data is the data field from the API schema.
	Data []FundingRateResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalAsksIncreaseDecreaseResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalAsksIncreaseDecreaseResponseDataItem struct {
	// GlobalAsksIncreaseDecrease is the globalAsksIncreaseDecrease field from the API schema.
	GlobalAsksIncreaseDecrease float64 `json:"globalAsksIncreaseDecrease"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalAsksIncreaseDecreaseResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalAsksIncreaseDecreaseResponse is generated from the Hyblock OpenAPI schema.
type GlobalAsksIncreaseDecreaseResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalAsksIncreaseDecreaseResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalBidAskResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalBidAskResponseDataItem struct {
	// GlobalAsk is the globalAsk field from the API schema.
	GlobalAsk float64 `json:"globalAsk"`
	// GlobalBid is the globalBid field from the API schema.
	GlobalBid float64 `json:"globalBid"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalBidAskResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalBidAskResponse is generated from the Hyblock OpenAPI schema.
type GlobalBidAskResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalBidAskResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalBidAskDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalBidAskDeltaResponseDataItem struct {
	// GlobalBidAskDelta is the globalBidAskDelta field from the API schema.
	GlobalBidAskDelta float64 `json:"globalBidAskDelta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalBidAskDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalBidAskDeltaResponse is generated from the Hyblock OpenAPI schema.
type GlobalBidAskDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalBidAskDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalBidAskRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalBidAskRatioResponseDataItem struct {
	// GlobalBidAskRatio is the globalBidAskRatio field from the API schema.
	GlobalBidAskRatio float64 `json:"globalBidAskRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalBidAskRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalBidAskRatioResponse is generated from the Hyblock OpenAPI schema.
type GlobalBidAskRatioResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalBidAskRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalBidAskRatioIncreaseDecreaseResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalBidAskRatioIncreaseDecreaseResponseDataItem struct {
	// GlobalBidAskRatioIncreaseDecrease is the globalBidAskRatioIncreaseDecrease field from the API schema.
	GlobalBidAskRatioIncreaseDecrease float64 `json:"globalBidAskRatioIncreaseDecrease"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalBidAskRatioIncreaseDecreaseResponseDataItem) UnixTimestamp() int64 {
	return v.OpenDate.Unix()
}

// GlobalBidAskRatioIncreaseDecreaseResponse is generated from the Hyblock OpenAPI schema.
type GlobalBidAskRatioIncreaseDecreaseResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalBidAskRatioIncreaseDecreaseResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalBidsIncreaseDecreaseResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalBidsIncreaseDecreaseResponseDataItem struct {
	// GlobalBidsIncreaseDecrease is the globalBidsIncreaseDecrease field from the API schema.
	GlobalBidsIncreaseDecrease float64 `json:"globalBidsIncreaseDecrease"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalBidsIncreaseDecreaseResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalBidsIncreaseDecreaseResponse is generated from the Hyblock OpenAPI schema.
type GlobalBidsIncreaseDecreaseResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalBidsIncreaseDecreaseResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalCombinedBookResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalCombinedBookResponseDataItem struct {
	// GlobalCombinedBook is the globalCombinedBook field from the API schema.
	GlobalCombinedBook float64 `json:"globalCombinedBook"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalCombinedBookResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalCombinedBookResponse is generated from the Hyblock OpenAPI schema.
type GlobalCombinedBookResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalCombinedBookResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LimitOrderAverageSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type LimitOrderAverageSizeResponseDataItem struct {
	// Buy is the buy field from the API schema.
	Buy float64 `json:"buy"`
	// Delta is the delta field from the API schema.
	Delta float64 `json:"delta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Sell is the sell field from the API schema.
	Sell float64 `json:"sell"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LimitOrderAverageSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LimitOrderAverageSizeResponse is generated from the Hyblock OpenAPI schema.
type LimitOrderAverageSizeResponse struct {
	// Data is the data field from the API schema.
	Data []LimitOrderAverageSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LimitOrderCountResponseDataItem is generated from the Hyblock OpenAPI schema.
type LimitOrderCountResponseDataItem struct {
	// Buy is the buy field from the API schema.
	Buy float64 `json:"buy"`
	// Delta is the delta field from the API schema.
	Delta float64 `json:"delta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Sell is the sell field from the API schema.
	Sell float64 `json:"sell"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LimitOrderCountResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LimitOrderCountResponse is generated from the Hyblock OpenAPI schema.
type LimitOrderCountResponse struct {
	// Data is the data field from the API schema.
	Data []LimitOrderCountResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LimitOrderCountRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type LimitOrderCountRatioResponseDataItem struct {
	// LimitOrderCountRatio is the limitOrderCountRatio field from the API schema.
	LimitOrderCountRatio float64 `json:"limitOrderCountRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LimitOrderCountRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LimitOrderCountRatioResponse is generated from the Hyblock OpenAPI schema.
type LimitOrderCountRatioResponse struct {
	// Data is the data field from the API schema.
	Data []LimitOrderCountRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalLiquidationCountResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalLiquidationCountResponseDataItem struct {
	// LongCount is the longCount field from the API schema.
	LongCount float64 `json:"longCount"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortCount is the shortCount field from the API schema.
	ShortCount float64 `json:"shortCount"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalLiquidationCountResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalLiquidationCountResponse is generated from the Hyblock OpenAPI schema.
type GlobalLiquidationCountResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalLiquidationCountResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// GlobalLiquidationSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type GlobalLiquidationSizeResponseDataItem struct {
	// LongLiquidation is the longLiquidation field from the API schema.
	LongLiquidation float64 `json:"longLiquidation"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortLiquidation is the shortLiquidation field from the API schema.
	ShortLiquidation float64 `json:"shortLiquidation"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v GlobalLiquidationSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// GlobalLiquidationSizeResponse is generated from the Hyblock OpenAPI schema.
type GlobalLiquidationSizeResponse struct {
	// Data is the data field from the API schema.
	Data []GlobalLiquidationSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// MarketImbalanceIndexResponseDataItem is generated from the Hyblock OpenAPI schema.
type MarketImbalanceIndexResponseDataItem struct {
	// MarketImbalanceIndex is the marketImbalanceIndex field from the API schema.
	MarketImbalanceIndex float64 `json:"marketImbalanceIndex"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v MarketImbalanceIndexResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// MarketImbalanceIndexResponse is generated from the Hyblock OpenAPI schema.
type MarketImbalanceIndexResponse struct {
	// Data is the data field from the API schema.
	Data []MarketImbalanceIndexResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// MarketOrderAverageSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type MarketOrderAverageSizeResponseDataItem struct {
	// Buy is the buy field from the API schema.
	Buy float64 `json:"buy"`
	// Delta is the delta field from the API schema.
	Delta float64 `json:"delta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Sell is the sell field from the API schema.
	Sell float64 `json:"sell"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v MarketOrderAverageSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// MarketOrderAverageSizeResponse is generated from the Hyblock OpenAPI schema.
type MarketOrderAverageSizeResponse struct {
	// Data is the data field from the API schema.
	Data []MarketOrderAverageSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// MarketOrderCountResponseDataItem is generated from the Hyblock OpenAPI schema.
type MarketOrderCountResponseDataItem struct {
	// Buy is the buy field from the API schema.
	Buy float64 `json:"buy"`
	// Delta is the delta field from the API schema.
	Delta float64 `json:"delta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Sell is the sell field from the API schema.
	Sell float64 `json:"sell"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v MarketOrderCountResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// MarketOrderCountResponse is generated from the Hyblock OpenAPI schema.
type MarketOrderCountResponse struct {
	// Data is the data field from the API schema.
	Data []MarketOrderCountResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// MarketOrderCountRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type MarketOrderCountRatioResponseDataItem struct {
	// MarketOrderCountRatio is the marketOrderCountRatio field from the API schema.
	MarketOrderCountRatio float64 `json:"marketOrderCountRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v MarketOrderCountRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// MarketOrderCountRatioResponse is generated from the Hyblock OpenAPI schema.
type MarketOrderCountRatioResponse struct {
	// Data is the data field from the API schema.
	Data []MarketOrderCountRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// ParticipationRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type ParticipationRatioResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ParticipationRatio is the participationRatio field from the API schema.
	ParticipationRatio float64 `json:"participationRatio"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v ParticipationRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// ParticipationRatioResponse is generated from the Hyblock OpenAPI schema.
type ParticipationRatioResponse struct {
	// Data is the data field from the API schema.
	Data []ParticipationRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// SellVolumeResponseDataItem is generated from the Hyblock OpenAPI schema.
type SellVolumeResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// SellVolume is the sellVolume field from the API schema.
	SellVolume float64 `json:"sellVolume"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v SellVolumeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// SellVolumeResponse is generated from the Hyblock OpenAPI schema.
type SellVolumeResponse struct {
	// Data is the data field from the API schema.
	Data []SellVolumeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// StopLossSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type StopLossSizeResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// StopLossSize is the stopLossSize field from the API schema.
	StopLossSize float64 `json:"stopLossSize"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v StopLossSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// StopLossSizeResponse is generated from the Hyblock OpenAPI schema.
type StopLossSizeResponse struct {
	// Data is the data field from the API schema.
	Data []StopLossSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TakeProfitSizeResponseDataItem is generated from the Hyblock OpenAPI schema.
type TakeProfitSizeResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TakeProfitSize is the takeProfitSize field from the API schema.
	TakeProfitSize float64 `json:"takeProfitSize"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TakeProfitSizeResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TakeProfitSizeResponse is generated from the Hyblock OpenAPI schema.
type TakeProfitSizeResponse struct {
	// Data is the data field from the API schema.
	Data []TakeProfitSizeResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TradeCountResponseDataItem is generated from the Hyblock OpenAPI schema.
type TradeCountResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TradeCount is the tradeCount field from the API schema.
	TradeCount float64 `json:"tradeCount"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TradeCountResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TradeCountResponse is generated from the Hyblock OpenAPI schema.
type TradeCountResponse struct {
	// Data is the data field from the API schema.
	Data []TradeCountResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TraderSentimentGapResponseDataItem is generated from the Hyblock OpenAPI schema.
type TraderSentimentGapResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TraderSentimentGap is the traderSentimentGap field from the API schema.
	TraderSentimentGap float64 `json:"traderSentimentGap"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TraderSentimentGapResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TraderSentimentGapResponse is generated from the Hyblock OpenAPI schema.
type TraderSentimentGapResponse struct {
	// Data is the data field from the API schema.
	Data []TraderSentimentGapResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TransferOfContractsResponseDataItem is generated from the Hyblock OpenAPI schema.
type TransferOfContractsResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TransferOfContracts is the transferOfContracts field from the API schema.
	TransferOfContracts float64 `json:"transferOfContracts"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TransferOfContractsResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TransferOfContractsResponse is generated from the Hyblock OpenAPI schema.
type TransferOfContractsResponse struct {
	// Data is the data field from the API schema.
	Data []TransferOfContractsResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TrueRetailLongShortResponseDataItem is generated from the Hyblock OpenAPI schema.
type TrueRetailLongShortResponseDataItem struct {
	// LongPct is the longPct field from the API schema.
	LongPct float64 `json:"longPct"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortPct is the shortPct field from the API schema.
	ShortPct float64 `json:"shortPct"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TrueRetailLongShortResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TrueRetailLongShortResponse is generated from the Hyblock OpenAPI schema.
type TrueRetailLongShortResponse struct {
	// Data is the data field from the API schema.
	Data []TrueRetailLongShortResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// VolumeRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type VolumeRatioResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// VolumeRatio is the volumeRatio field from the API schema.
	VolumeRatio float64 `json:"volumeRatio"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v VolumeRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// VolumeRatioResponse is generated from the Hyblock OpenAPI schema.
type VolumeRatioResponse struct {
	// Data is the data field from the API schema.
	Data []VolumeRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// WhalePositionDominanceResponseDataItem is generated from the Hyblock OpenAPI schema.
type WhalePositionDominanceResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// WhalePositionDominance is the whalePositionDominance field from the API schema.
	WhalePositionDominance float64 `json:"whalePositionDominance"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v WhalePositionDominanceResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// WhalePositionDominanceResponse is generated from the Hyblock OpenAPI schema.
type WhalePositionDominanceResponse struct {
	// Data is the data field from the API schema.
	Data []WhalePositionDominanceResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// KlinesResponse is generated from the Hyblock OpenAPI schema.
type KlinesResponse struct {
	// Data is the data field from the API schema.
	Data []Candle `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiquidationResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiquidationResponseDataItem struct {
	// LongCount is the longCount field from the API schema.
	LongCount int64 `json:"longCount"`
	// LongLiquidation is the longLiquidation field from the API schema.
	LongLiquidation float64 `json:"longLiquidation"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortCount is the shortCount field from the API schema.
	ShortCount int64 `json:"shortCount"`
	// ShortLiquidation is the shortLiquidation field from the API schema.
	ShortLiquidation float64 `json:"shortLiquidation"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiquidationResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// LiquidationResponse is generated from the Hyblock OpenAPI schema.
type LiquidationResponse struct {
	// Data is the data field from the API schema.
	Data []LiquidationResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiquidationHeatmapResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiquidationHeatmapResponseDataItem struct {
	// EndingPrice is the endingPrice field from the API schema.
	EndingPrice float64 `json:"endingPrice"`
	// Side is the side field from the API schema.
	Side string `json:"side"`
	// Size is the size field from the API schema.
	Size float64 `json:"size"`
	// StartingPrice is the startingPrice field from the API schema.
	StartingPrice float64 `json:"startingPrice"`
	// Timestamp is the timestamp field from the API schema.
	Timestamp UnixTime `json:"timestamp"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiquidationHeatmapResponseDataItem) UnixTimestamp() int64 { return v.Timestamp.Unix() }

// LiquidationHeatmapResponse is generated from the Hyblock OpenAPI schema.
type LiquidationHeatmapResponse struct {
	// Data is the data field from the API schema.
	Data []LiquidationHeatmapResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiquidationLevelResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiquidationLevelResponseDataItem struct {
	// CreationDate is the creationDate field from the API schema.
	CreationDate UnixTime `json:"creationDate"`
	// Leverage is the leverage field from the API schema.
	Leverage string `json:"leverage"`
	// OpenDuration is the openDuration field from the API schema.
	OpenDuration int64 `json:"openDuration"`
	// Price is the price field from the API schema.
	Price float64 `json:"price"`
	// Side is the side field from the API schema.
	Side string `json:"side"`
	// Size is the size field from the API schema.
	Size float64 `json:"size"`
	// Timestamp is the timestamp field from the API schema.
	Timestamp UnixTime `json:"timestamp"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiquidationLevelResponseDataItem) UnixTimestamp() int64 { return v.Timestamp.Unix() }

// LiquidationLevelResponse is generated from the Hyblock OpenAPI schema.
type LiquidationLevelResponse struct {
	// Data is the data field from the API schema.
	Data []LiquidationLevelResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// LiquidationLevelsTVResponseDataItem is generated from the Hyblock OpenAPI schema.
type LiquidationLevelsTVResponseDataItem struct {
	// CreationDate is the creationDate field from the API schema.
	CreationDate UnixTime `json:"creationDate"`
	// Leverage is the leverage field from the API schema.
	Leverage string `json:"leverage"`
	// OpenDuration is the openDuration field from the API schema.
	OpenDuration int64 `json:"openDuration"`
	// Price is the price field from the API schema.
	Price float64 `json:"price"`
	// Side is the side field from the API schema.
	Side string `json:"side"`
	// Tier is the tier field from the API schema.
	Tier int64 `json:"tier"`
	// Timestamp is the timestamp field from the API schema.
	Timestamp UnixTime `json:"timestamp"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v LiquidationLevelsTVResponseDataItem) UnixTimestamp() int64 { return v.Timestamp.Unix() }

// LiquidationLevelsTVResponse is generated from the Hyblock OpenAPI schema.
type LiquidationLevelsTVResponse struct {
	// Data is the data field from the API schema.
	Data []LiquidationLevelsTVResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// MarginLendingRatioResponseDataItem is generated from the Hyblock OpenAPI schema.
type MarginLendingRatioResponseDataItem struct {
	// MarginLendingRatio is the marginLendingRatio field from the API schema.
	MarginLendingRatio float64 `json:"marginLendingRatio"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v MarginLendingRatioResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// MarginLendingRatioResponse is generated from the Hyblock OpenAPI schema.
type MarginLendingRatioResponse struct {
	// Data is the data field from the API schema.
	Data []MarginLendingRatioResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// PositionHeatmapResponseDataItem is generated from the Hyblock OpenAPI schema.
type PositionHeatmapResponseDataItem struct {
	// EndingPrice is the endingPrice field from the API schema.
	EndingPrice float64 `json:"endingPrice"`
	// Size is the size field from the API schema.
	Size float64 `json:"size"`
	// StartingPrice is the startingPrice field from the API schema.
	StartingPrice float64 `json:"startingPrice"`
}

// PositionHeatmapResponse is generated from the Hyblock OpenAPI schema.
type PositionHeatmapResponse struct {
	// Data is the data field from the API schema.
	Data []PositionHeatmapResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// OpenInterestResponse is generated from the Hyblock OpenAPI schema.
type OpenInterestResponse struct {
	// Data is the data field from the API schema.
	Data []Candle `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// PreviousDayLevelResponseDataItem is generated from the Hyblock OpenAPI schema.
type PreviousDayLevelResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// PDEq is the pdEq field from the API schema.
	PDEq float64 `json:"pdEq"`
	// PDHigh is the pdHigh field from the API schema.
	PDHigh float64 `json:"pdHigh"`
	// PDLow is the pdLow field from the API schema.
	PDLow float64 `json:"pdLow"`
	// PDOpen is the pdOpen field from the API schema.
	PDOpen float64 `json:"pdOpen"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v PreviousDayLevelResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// PreviousDayLevelResponse is generated from the Hyblock OpenAPI schema.
type PreviousDayLevelResponse struct {
	// Data is the data field from the API schema.
	Data []PreviousDayLevelResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// PreviousMonthLevelResponseDataItem is generated from the Hyblock OpenAPI schema.
type PreviousMonthLevelResponseDataItem struct {
	// CloseDate is the closeDate field from the API schema.
	CloseDate UnixTime `json:"closeDate"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// PMEq is the pmEq field from the API schema.
	PMEq float64 `json:"pmEq"`
	// PMHigh is the pmHigh field from the API schema.
	PMHigh float64 `json:"pmHigh"`
	// PMLow is the pmLow field from the API schema.
	PMLow float64 `json:"pmLow"`
	// PMOpen is the pmOpen field from the API schema.
	PMOpen float64 `json:"pmOpen"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v PreviousMonthLevelResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// PreviousMonthLevelResponse is generated from the Hyblock OpenAPI schema.
type PreviousMonthLevelResponse struct {
	// Data is the data field from the API schema.
	Data []PreviousMonthLevelResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// PreviousWeekLevelResponseDataItem is generated from the Hyblock OpenAPI schema.
type PreviousWeekLevelResponseDataItem struct {
	// CloseDate is the closeDate field from the API schema.
	CloseDate UnixTime `json:"closeDate"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// PWEq is the pwEq field from the API schema.
	PWEq float64 `json:"pwEq"`
	// PWHigh is the pwHigh field from the API schema.
	PWHigh float64 `json:"pwHigh"`
	// PWLow is the pwLow field from the API schema.
	PWLow float64 `json:"pwLow"`
	// PWOpen is the pwOpen field from the API schema.
	PWOpen float64 `json:"pwOpen"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v PreviousWeekLevelResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// PreviousWeekLevelResponse is generated from the Hyblock OpenAPI schema.
type PreviousWeekLevelResponse struct {
	// Data is the data field from the API schema.
	Data []PreviousWeekLevelResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// ProfileToolResponseData is generated from the Hyblock OpenAPI schema.
type ProfileToolResponseData struct {
	// CurrentPrice is the currentPrice field from the API schema.
	CurrentPrice float64 `json:"currentPrice"`
	// Data is the data field from the API schema.
	Data []string `json:"data"`
	// EndDate is the endDate field from the API schema.
	EndDate UnixTime `json:"endDate"`
	// StartDate is the startDate field from the API schema.
	StartDate UnixTime `json:"startDate"`
}

// ProfileToolResponse is generated from the Hyblock OpenAPI schema.
type ProfileToolResponse struct {
	// Data is the data field from the API schema.
	Data ProfileToolResponseData `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// SlippageResponseDataItem is generated from the Hyblock OpenAPI schema.
type SlippageResponseDataItem struct {
	// AverageMax is the averageMax field from the API schema.
	AverageMax float64 `json:"averageMax"`
	// Max is the max field from the API schema.
	Max float64 `json:"max"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Total is the total field from the API schema.
	Total float64 `json:"total"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v SlippageResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// SlippageResponse is generated from the Hyblock OpenAPI schema.
type SlippageResponse struct {
	// Data is the data field from the API schema.
	Data []SlippageResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// SqueezeIntensityResponseDataItem is generated from the Hyblock OpenAPI schema.
type SqueezeIntensityResponseDataItem struct {
	// Long is the long field from the API schema.
	Long float64 `json:"long"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// Short is the short field from the API schema.
	Short float64 `json:"short"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v SqueezeIntensityResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// SqueezeIntensityResponse is generated from the Hyblock OpenAPI schema.
type SqueezeIntensityResponse struct {
	// Data is the data field from the API schema.
	Data []SqueezeIntensityResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// PremiumP2PResponseDataItem is generated from the Hyblock OpenAPI schema.
type PremiumP2PResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// USDCPremium is the usdcPremium field from the API schema.
	USDCPremium float64 `json:"usdcPremium"`
	// USDTPremium is the usdtPremium field from the API schema.
	USDTPremium float64 `json:"usdtPremium"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v PremiumP2PResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// PremiumP2PResponse is generated from the Hyblock OpenAPI schema.
type PremiumP2PResponse struct {
	// Data is the data field from the API schema.
	Data []PremiumP2PResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// StopLossSpreadResponseDataItem is generated from the Hyblock OpenAPI schema.
type StopLossSpreadResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// StopLossSpread is the stopLossSpread field from the API schema.
	StopLossSpread float64 `json:"stopLossSpread"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v StopLossSpreadResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// StopLossSpreadResponse is generated from the Hyblock OpenAPI schema.
type StopLossSpreadResponse struct {
	// Data is the data field from the API schema.
	Data []StopLossSpreadResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TakeProfitSpreadResponseDataItem is generated from the Hyblock OpenAPI schema.
type TakeProfitSpreadResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TakeProfitSpread is the takeProfitSpread field from the API schema.
	TakeProfitSpread float64 `json:"takeProfitSpread"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TakeProfitSpreadResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TakeProfitSpreadResponse is generated from the Hyblock OpenAPI schema.
type TakeProfitSpreadResponse struct {
	// Data is the data field from the API schema.
	Data []TakeProfitSpreadResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderAverageLeverageDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderAverageLeverageDeltaResponseDataItem struct {
	// AvgLevDelta is the avgLevDelta field from the API schema.
	AvgLevDelta float64 `json:"avgLevDelta"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderAverageLeverageDeltaResponseDataItem) UnixTimestamp() int64 {
	return v.OpenDate.Unix()
}

// TopTraderAverageLeverageDeltaResponse is generated from the Hyblock OpenAPI schema.
type TopTraderAverageLeverageDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderAverageLeverageDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderAverageLeverageUsedResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderAverageLeverageUsedResponseDataItem struct {
	// AvgLongLev is the avgLongLev field from the API schema.
	AvgLongLev float64 `json:"avgLongLev"`
	// AvgShortLev is the avgShortLev field from the API schema.
	AvgShortLev float64 `json:"avgShortLev"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderAverageLeverageUsedResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TopTraderAverageLeverageUsedResponse is generated from the Hyblock OpenAPI schema.
type TopTraderAverageLeverageUsedResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderAverageLeverageUsedResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderMarginUsedResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderMarginUsedResponseDataItem struct {
	// LongMargin is the longMargin field from the API schema.
	LongMargin float64 `json:"longMargin"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// ShortMargin is the shortMargin field from the API schema.
	ShortMargin float64 `json:"shortMargin"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderMarginUsedResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TopTraderMarginUsedResponse is generated from the Hyblock OpenAPI schema.
type TopTraderMarginUsedResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderMarginUsedResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TopTraderMarginUsedDeltaResponseDataItem is generated from the Hyblock OpenAPI schema.
type TopTraderMarginUsedDeltaResponseDataItem struct {
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
	// TopTraderMarginDelta is the topTraderMarginDelta field from the API schema.
	TopTraderMarginDelta float64 `json:"topTraderMarginDelta"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TopTraderMarginUsedDeltaResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TopTraderMarginUsedDeltaResponse is generated from the Hyblock OpenAPI schema.
type TopTraderMarginUsedDeltaResponse struct {
	// Data is the data field from the API schema.
	Data []TopTraderMarginUsedDeltaResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// TwitterResponseDataItem is generated from the Hyblock OpenAPI schema.
type TwitterResponseDataItem struct {
	// Count is the count field from the API schema.
	Count int64 `json:"count"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v TwitterResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// TwitterResponse is generated from the Hyblock OpenAPI schema.
type TwitterResponse struct {
	// Data is the data field from the API schema.
	Data []TwitterResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}

// WBTCMintBurnResponseDataItem is generated from the Hyblock OpenAPI schema.
type WBTCMintBurnResponseDataItem struct {
	// Burn is the burn field from the API schema.
	Burn float64 `json:"burn"`
	// Mint is the mint field from the API schema.
	Mint float64 `json:"mint"`
	// OpenDate is the openDate field from the API schema.
	OpenDate UnixTime `json:"openDate"`
}

// UnixTimestamp returns the primary timestamp as Unix seconds.
func (v WBTCMintBurnResponseDataItem) UnixTimestamp() int64 { return v.OpenDate.Unix() }

// WBTCMintBurnResponse is generated from the Hyblock OpenAPI schema.
type WBTCMintBurnResponse struct {
	// Data is the data field from the API schema.
	Data []WBTCMintBurnResponseDataItem `json:"data"`
	// Metadata is the metadata field from the API schema.
	Metadata Metadata `json:"metadata"`
}
