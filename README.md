# hyblock-go

![Hyblock Go — Go SDK for Hyblock Capital](https://i.postimg.cc/q7BVW4YL/hyblock-go-golang-hero-github.jpg)

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.22-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![CI](https://github.com/tigusigalpa/hyblock-go/actions/workflows/ci.yml/badge.svg)](https://github.com/tigusigalpa/hyblock-go/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/gh/tigusigalpa/hyblock-go/graph/badge.svg)](https://codecov.io/gh/tigusigalpa/hyblock-go)
[![CodeQL](https://github.com/tigusigalpa/hyblock-go/actions/workflows/codeql.yml/badge.svg)](https://github.com/tigusigalpa/hyblock-go/actions/workflows/codeql.yml)
[![Dependabot](https://img.shields.io/badge/Dependabot-configured-025E8C?logo=dependabot&logoColor=white)](.github/dependabot.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/tigusigalpa/hyblock-go.svg)](https://pkg.go.dev/github.com/tigusigalpa/hyblock-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/tigusigalpa/hyblock-go)](https://goreportcard.com/report/github.com/tigusigalpa/hyblock-go)

Go SDK for the [Hyblock Capital API v2](https://docs.hyblockcapital.com/). It uses only the Go standard library, supports `context.Context` everywhere, typed errors, retries, client-side rate limiting, pagination helpers, and typed models for documented endpoints.

## About Hyblock Capital

[Hyblock Capital](https://hyblockcapital.com) provides crypto derivatives and market-microstructure data: open interest, liquidation levels and heatmaps, orderflow, orderbook metrics, funding, long/short positioning, sentiment, and global cross-exchange aggregates. The public API documentation is available at [docs.hyblockcapital.com](https://docs.hyblockcapital.com/).

## Installation

```bash
go get github.com/tigusigalpa/hyblock-go
```

```go
import hyblock "github.com/tigusigalpa/hyblock-go"
```

### Module-path note

The original project brief mentioned the namespace `github.com/Tigusigalpa/Hyblock`, while the GitHub repository is `github.com/tigusigalpa/hyblock-go`. Go module paths must resolve to the actual VCS repository; a mismatch would make `go get` fail or produce a “module declares its path as …” error. For that reason `go.mod` intentionally uses the working canonical path **`github.com/tigusigalpa/hyblock-go`**. If the repository is later renamed or a vanity import endpoint is added, the module path can be migrated in a major release.

Requires Go **1.22+**. There are **no external Go dependencies**.

## Quickstart

Set the key in the environment (do not commit it):

```bash
export HYBLOCK_API_KEY="your-api-key"
```

Then make the same first Open Interest request shown in the official quickstart:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    hyblock "github.com/tigusigalpa/hyblock-go"
)

func main() {
    client, err := hyblock.NewClientFromEnv(
        hyblock.WithRateLimit(hyblock.FreeRateLimitRPM, hyblock.FreeRateLimitBurst),
    )
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    resp, err := client.OpenInterest(ctx, hyblock.OpenInterestParams{
        Coin:      "BTC",
        Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
        Timeframe: hyblock.Timeframe1h,
        Limit:     hyblock.Ptr(5),
    })
    if err != nil {
        log.Fatal(err)
    }
    for _, candle := range resp.Data {
        fmt.Println(candle.OpenDate.Time(), candle.Open, candle.High, candle.Low, candle.Close)
    }
}
```

A client can also be constructed explicitly:

```go
client, err := hyblock.NewClient("your-api-key",
    hyblock.WithTimeout(15*time.Second),
    hyblock.WithRetry(5, 500*time.Millisecond),
    hyblock.WithRateLimit(150, 3), // Advanced plan
)
```

`NewClient` returns an error for an empty key. The key is sent as `x-api-key` on every request. The legacy OAuth2 flow (`POST /oauth2/token` plus `Authorization: Bearer`) is deprecated upstream and is intentionally **not implemented**.

## Configuration

| Option | Purpose | Default |
| --- | --- | --- |
| `WithHTTPClient` | Supply a custom `*http.Client` (zero timeout falls back to 30 seconds) | 30-second client |
| `WithBaseURL` | Override API base URL, useful for tests | `https://api.hyblockcapital.com/v2` |
| `WithTimeout` | HTTP timeout | 30 seconds |
| `WithRetry` | Maximum attempts and base backoff | 5 attempts, 500 ms |
| `WithMaxRetryDelay` | Cap local exponential backoff (not server `Retry-After`) | 10 seconds |
| `WithRateLimit` | Client-side token bucket `(rpm, burst)` | Professional: 600 rpm, burst 20 |
| `WithLogger` | Optional `Debugf`/`Infof`/`Warnf` logger | no-op |
| `WithUserAgent` | Override user agent | `hyblock-go/0.1.0 (+https://github.com/tigusigalpa/hyblock-go)` |

The client follows same-origin redirects but refuses redirects to a different
host, port, or scheme to prevent leaking the API key. Use HTTPS for real API
credentials. The supplied HTTP client is copied; custom redirect policies are
preserved within that security boundary.

## Plans, history, and rate limits

| Plan | Endpoints | History | Rate limit | Daily cap |
| --- | --- | --- | --- | --- |
| Free | Free endpoints | 10 days | 30 req/min, burst 1 | 25,000 |
| Advanced | Free + Advanced endpoints | 90 days monthly / 1 year yearly | 150 req/min, burst 3 | 216,000 |
| Professional | All endpoints | 1 year monthly / 3 years yearly | 600 req/min, burst 20 | 780,000 |

Daily caps reset at 00:00 UTC. The SDK default is the Professional client-side limiter because it must not assume a lower plan. Configure the limiter for your actual plan:

```go
hyblock.WithRateLimit(hyblock.FreeRateLimitRPM, hyblock.FreeRateLimitBurst)
hyblock.WithRateLimit(hyblock.AdvancedRateLimitRPM, hyblock.AdvancedRateLimitBurst)
hyblock.WithRateLimit(hyblock.ProfessionalRateLimitRPM, hyblock.ProfessionalRateLimitBurst)
```

The limiter is implemented locally in the SDK; `golang.org/x/time/rate` is not used. It is per client instance, not a distributed limiter, and does not track the plan's daily API quota.

## Errors and retries

Error bodies are parsed into `APIError`:

```go
var apiErr *hyblock.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.ErrorCode, apiErr.Message)
}
```

Use sentinel errors and concrete types with `errors.Is` / `errors.As`:

```go
switch {
case errors.Is(err, hyblock.ErrRateLimited):
    var rateErr *hyblock.RateLimitError
    if errors.As(err, &rateErr) {
        fmt.Println("retry-after:", rateErr.APIError.RetryAfter)
    }
case errors.Is(err, hyblock.ErrForbidden):
    var planErr *hyblock.PlanError
    if errors.As(err, &planErr) {
        fmt.Println("required plan:", planErr.RequiredPlan)
    }
case errors.Is(err, hyblock.ErrInvalidInput):
    fmt.Println("check /catalog for a supported coin/exchange pair")
}
```

Retry policy:

- retries only HTTP `429`, `500`, `502`, `503`, and `504`;
- never retries `400`, `401`, `403`, or `422`;
- honors `Retry-After` when present;
- otherwise uses exponential backoff with jitter;
- default maximum is 5 attempts including the initial request;
- every attempt respects `context.Context` cancellation and deadlines.

Set a deadline on the context to bound the complete operation, including
rate-limit waits and retry delays. The HTTP client timeout applies to an
individual HTTP request, not the entire retry loop.

Client-side parameter validation returns `*ParamError` without making a
network request. Both local invalid parameters and API `INVALID_INPUT` errors
match `errors.Is(err, hyblock.ErrInvalidInput)`. Typed methods treat empty,
malformed or missing/`null` JSON data as an error; an explicit empty array
(`{"data":[]}`) is a valid empty time series.

## Pagination and long history

Most time-series endpoints use `startTime`/`endTime` Unix seconds, `limit`, and `sort`. The generic `FetchAll` helper and the `OpenInterest` convenience wrapper advance the time window safely and stop after at most 10,000 iterations.

Fetch three months of daily open interest:

```go
end := time.Now().UTC().Truncate(24 * time.Hour)
start := end.AddDate(0, -3, 0)

candles, err := client.FetchAllOpenInterest(ctx, hyblock.OpenInterestParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe: hyblock.Timeframe1d,
    StartTime: hyblock.UnixSeconds(start),
    EndTime:   hyblock.UnixSeconds(end),
})
```

For other typed candle series use `FetchAll[T]` with `params.Values()` after validation, or consume pages incrementally with `Pages[T]`. Choose bounds aligned to the requested timeframe. The helpers force ascending order, require unique timestamps within the range, and continue until the end of the range or an empty page, even after a short page. They report unexpected repeated or out-of-range data instead of silently returning a partial series.

Do not use these helpers for snapshot/heatmap records with multiple items per
timestamp. Since the API's normalization is per request, pagination with
`advanceFilter=normalize` is rejected; fetch the raw history and normalize the
complete result if needed. Single endpoint calls still support normalization
where documented.

## Request model notes

- Unix timestamps in requests and responses are seconds, not milliseconds. Response timestamp fields use `UnixTime`; call `.Time()` for a UTC `time.Time`.
- Documented timeframes are `1m`, `5m`, `15m`, `1h`, `4h`, and `1d`. The current OpenAPI pages do **not** list `30m` or `12h` for time-series endpoints.
- `advanceFilter=normalize` selects the documented 0–100 normalization; `none` is the default raw-value mode.
- `advanceFilter=anchor_1h`, `anchor_4h`, and `anchor_1d` implement the anchored variants.
- The documentation does not state that `limit` is mutually exclusive with `startTime`/`endTime`; the SDK validates documented values, non-negative Unix timestamps, and `startTime <= endTime` without inventing extra restrictions.
- Some endpoints accept comma-separated exchanges. Use plain strings or `JoinExchanges`.
- `marketTypes` is exposed as a typed string but intentionally not enum-validated globally: the documentation uses `spot`/`perpetuals` for order-book endpoints, while funding/open-interest pages variously document `perp_coin` and `per_coin`. Constants for all documented spellings are provided.
- Exact optional/required parameters are generated per endpoint in `params_generated.go` and validated before network I/O. Open-ended or exchange-dependent vocabularies such as `category` and `member` are passed through rather than hard-coded.

## Deprecated and decommissioned endpoints

Hyblock has deprecated the old anchored endpoints such as `/anchoredCVD` and now documents replacements of the form `/volumeDelta?advanceFilter=anchor_1h|anchor_4h|anchor_1d`. SDK methods such as `AnchoredCVD` are therefore compatibility wrappers around the official replacement endpoints and require an anchor `AdvanceFilter`.

`LeaderboardNotionalProfit`, `LeaderboardROEProfit`, and `UserBotRatio` are decommissioned upstream and currently documented as returning HTTP 410 Gone. The methods exist for completeness, but callers should expect `ErrGone` from the live API.

## Endpoint coverage

The SDK covers **123 documented API operations** from the current Hyblock OpenAPI pages. “Runtime request” is shown explicitly for deprecated compatibility wrappers.

### System

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `DataAvailability` | `/dataAvailability` | `/dataAvailability` | active | [docs](https://docs.hyblockcapital.com/data-availability) |
| `Ping` | `/ping` | `/ping` | active | [docs](https://docs.hyblockcapital.com/health-check) |

### Catalog

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `Catalog` | `/catalog` | `/catalog` | active | [docs](https://docs.hyblockcapital.com/catalog) |
| `EndpointInfo` | `/endpointInfo` | `/endpointInfo` | active | [docs](https://docs.hyblockcapital.com/endpoint-info-47699977e0) |

### Orderflow & Open Interest

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `AnchoredCVD` | `/anchoredCVD` | `/volumeDelta` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-cvd) |
| `AnchoredOIDelta` | `/anchoredOIDelta` | `/openInterestDelta` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-oi-delta) |
| `BotTracker` | `/botTracker` | `/botTracker` | active | [docs](https://docs.hyblockcapital.com/bot-tracker) |
| `BuySellTradeCountRatio` | `/buySellTradeCountRatio` | `/buySellTradeCountRatio` | active | [docs](https://docs.hyblockcapital.com/buy-sell-trade-count-ratio) |
| `BuyVolume` | `/buyVolume` | `/buyVolume` | active | [docs](https://docs.hyblockcapital.com/buy-volume) |
| `ExchangePremium` | `/exchangePremium` | `/exchangePremium` | active | [docs](https://docs.hyblockcapital.com/exchange-premium) |
| `Kline` | `/klines` | `/klines` | active | [docs](https://docs.hyblockcapital.com/kline) |
| `LimitOrderAverageSize` | `/limitOrderAverageSize` | `/limitOrderAverageSize` | active | [docs](https://docs.hyblockcapital.com/limit-order-average-size) |
| `LimitOrderCount` | `/limitOrderCount` | `/limitOrderCount` | active | [docs](https://docs.hyblockcapital.com/limit-order-count) |
| `LimitOrderCountRatio` | `/limitOrderCountRatio` | `/limitOrderCountRatio` | active | [docs](https://docs.hyblockcapital.com/limit-order-count-ratio) |
| `MarketOrderAverageSize` | `/marketOrderAverageSize` | `/marketOrderAverageSize` | active | [docs](https://docs.hyblockcapital.com/market-order-average-size) |
| `MarketOrderCount` | `/marketOrderCount` | `/marketOrderCount` | active | [docs](https://docs.hyblockcapital.com/market-order-count) |
| `MarketOrderCountRatio` | `/marketOrderCountRatio` | `/marketOrderCountRatio` | active | [docs](https://docs.hyblockcapital.com/market-order-count-ratio) |
| `OpenInterest` | `/openInterest` | `/openInterest` | active | [docs](https://docs.hyblockcapital.com/open-interest) |
| `OpenInterestDelta` | `/openInterestDelta` | `/openInterestDelta` | active | [docs](https://docs.hyblockcapital.com/open-interest-delta) |
| `ParticipationRatio` | `/participationRatio` | `/participationRatio` | active | [docs](https://docs.hyblockcapital.com/participation-ratio) |
| `PreviousDayLevel` | `/pdLevels` | `/pdLevels` | active | [docs](https://docs.hyblockcapital.com/previous-day-level) |
| `PreviousMonthLevel` | `/pmLevels` | `/pmLevels` | active | [docs](https://docs.hyblockcapital.com/previous-month-level) |
| `PreviousWeekLevel` | `/pwLevels` | `/pwLevels` | active | [docs](https://docs.hyblockcapital.com/previous-week-level) |
| `SellVolume` | `/sellVolume` | `/sellVolume` | active | [docs](https://docs.hyblockcapital.com/sell-volume) |
| `Slippage` | `/slippage` | `/slippage` | active | [docs](https://docs.hyblockcapital.com/slippage) |
| `TradeCount` | `/tradeCount` | `/tradeCount` | active | [docs](https://docs.hyblockcapital.com/trade-count-47188380e0) |
| `TransferOfContracts` | `/transferOfContracts` | `/transferOfContracts` | active | [docs](https://docs.hyblockcapital.com/transfer-of-contracts) |
| `VolumeDelta` | `/volumeDelta` | `/volumeDelta` | active | [docs](https://docs.hyblockcapital.com/volume-delta) |
| `VolumeRatio` | `/volumeRatio` | `/volumeRatio` | active | [docs](https://docs.hyblockcapital.com/volume-ratio) |

### Funding Rate

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `FundingRate` | `/fundingRate` | `/fundingRate` | active | [docs](https://docs.hyblockcapital.com/funding-rate) |

### Longs & Shorts

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `AnchoredCLS` | `/anchoredCLS` | `/netLongShort` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-cls) |
| `AnchoredCLSD` | `/anchoredCLSD` | `/netLongShortDelta` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-clsd) |
| `AnchoredGlobalAccounts` | `/anchoredGlobalAccounts` | `/globalAccounts` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-global-accounts) |
| `AnchoredTopTraderAccounts` | `/anchoredTopTraderAccounts` | `/topTraderAccounts` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-top-trader-accounts) |
| `AnchoredTopTraderPositions` | `/anchoredTopTraderPositions` | `/topTraderPositions` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-top-trader-positions) |
| `AnchoredWhaleRetailDelta` | `/anchoredWhaleRetailDelta` | `/whaleRetailDelta` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-whale-retail-delta) |
| `GlobalAccounts` | `/globalAccounts` | `/globalAccounts` | active | [docs](https://docs.hyblockcapital.com/global-accounts) |
| `NetLongShort` | `/netLongShort` | `/netLongShort` | active | [docs](https://docs.hyblockcapital.com/net-long-short) |
| `NetLongShortDelta` | `/netLongShortDelta` | `/netLongShortDelta` | active | [docs](https://docs.hyblockcapital.com/net-long-short-delta) |
| `TopTraderAccounts` | `/topTraderAccounts` | `/topTraderAccounts` | active | [docs](https://docs.hyblockcapital.com/top-trader-accounts) |
| `TopTraderPositions` | `/topTraderPositions` | `/topTraderPositions` | active | [docs](https://docs.hyblockcapital.com/top-trader-positions) |
| `TraderSentimentGap` | `/traderSentimentGap` | `/traderSentimentGap` | active | [docs](https://docs.hyblockcapital.com/trader-sentiment-gap) |
| `TrueRetailLongShort` | `/trueRetailLongShort` | `/trueRetailLongShort` | active | [docs](https://docs.hyblockcapital.com/true-retail-long-short) |
| `WhalePositionDominance` | `/whalePositionDominance` | `/whalePositionDominance` | active | [docs](https://docs.hyblockcapital.com/whale-position-dominance) |
| `WhaleRetailDelta` | `/whaleRetailDelta` | `/whaleRetailDelta` | active | [docs](https://docs.hyblockcapital.com/whale-retail-delta) |

### Orderbook

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `AsksIncreaseDecrease` | `/asksIncreaseDecrease` | `/asksIncreaseDecrease` | active | [docs](https://docs.hyblockcapital.com/asks-increase-decrease) |
| `BestBidAsk` | `/bestBidAsk` | `/bestBidAsk` | active | [docs](https://docs.hyblockcapital.com/best-bid-ask) |
| `BidAsk` | `/bidAsk` | `/bidAsk` | active | [docs](https://docs.hyblockcapital.com/bid-ask) |
| `BidAskDelta` | `/bidAskDelta` | `/bidAskDelta` | active | [docs](https://docs.hyblockcapital.com/bid-ask-delta) |
| `BidAskRatio` | `/bidAskRatio` | `/bidAskRatio` | active | [docs](https://docs.hyblockcapital.com/bid-ask-ratio) |
| `BidAskRatioDiff` | `/bidAskRatioDiff` | `/bidAskRatioDiff` | active | [docs](https://docs.hyblockcapital.com/bid-ask-ratio-diff) |
| `BidsAskSpread` | `/bidsAskSpread` | `/bidsAskSpread` | active | [docs](https://docs.hyblockcapital.com/bids-ask-spread) |
| `BidsIncreaseDecrease` | `/bidsIncreaseDecrease` | `/bidsIncreaseDecrease` | active | [docs](https://docs.hyblockcapital.com/bids-increase-decrease) |
| `CombinedBook` | `/combinedBook` | `/combinedBook` | active | [docs](https://docs.hyblockcapital.com/combined-book) |
| `MarketImbalanceIndex` | `/marketImbalanceIndex` | `/marketImbalanceIndex` | active | [docs](https://docs.hyblockcapital.com/market-imbalance-index) |
| `StopLossSize` | `/stopLossSize` | `/stopLossSize` | active | [docs](https://docs.hyblockcapital.com/stop-loss-size-47188381e0) |
| `StopLossSpread` | `/stopLossSpread` | `/stopLossSpread` | active | [docs](https://docs.hyblockcapital.com/stop-loss-spread-47188382e0) |
| `TakeProfitSize` | `/takeProfitSize` | `/takeProfitSize` | active | [docs](https://docs.hyblockcapital.com/take-profit-size-47188383e0) |
| `TakeProfitSpread` | `/takeProfitSpread` | `/takeProfitSpread` | active | [docs](https://docs.hyblockcapital.com/take-profit-spread-47188384e0) |

### Global Metrics

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `GlobalAsksIncreaseDecrease` | `/globalAsksIncreaseDecrease` | `/globalAsksIncreaseDecrease` | active | [docs](https://docs.hyblockcapital.com/global-asks-increase-decrease) |
| `GlobalBidAsk` | `/globalBidAsk` | `/globalBidAsk` | active | [docs](https://docs.hyblockcapital.com/global-bid-ask) |
| `GlobalBidAskDelta` | `/globalBidAskDelta` | `/globalBidAskDelta` | active | [docs](https://docs.hyblockcapital.com/global-bid-ask-delta) |
| `GlobalBidAskRatio` | `/globalBidAskRatio` | `/globalBidAskRatio` | active | [docs](https://docs.hyblockcapital.com/global-bid-ask-ratio) |
| `GlobalBidAskRatioIncreaseDecrease` | `/globalBidAskRatioIncreaseDecrease` | `/globalBidAskRatioIncreaseDecrease` | active | [docs](https://docs.hyblockcapital.com/global-bid-ask-ratio-increase-decrease) |
| `GlobalBidsIncreaseDecrease` | `/globalBidsIncreaseDecrease` | `/globalBidsIncreaseDecrease` | active | [docs](https://docs.hyblockcapital.com/global-bids-increase-decrease) |
| `GlobalBotTracker` | `/globalBotTracker` | `/globalBotTracker` | active | [docs](https://docs.hyblockcapital.com/global-bot-tracker) |
| `GlobalBuySellTradeCountRatio` | `/globalBuySellTradeCountRatio` | `/globalBuySellTradeCountRatio` | active | [docs](https://docs.hyblockcapital.com/global-buy-sell-trade-count-ratio) |
| `GlobalBuyVolume` | `/globalBuyVolume` | `/globalBuyVolume` | active | [docs](https://docs.hyblockcapital.com/global-buy-volume) |
| `GlobalCombinedBook` | `/globalCombinedBook` | `/globalCombinedBook` | active | [docs](https://docs.hyblockcapital.com/global-combined-book) |
| `GlobalFundingRate` | `/globalFundingRate` | `/globalFundingRate` | active | [docs](https://docs.hyblockcapital.com/global-funding-rate) |
| `GlobalGlobalAccounts` | `/globalGlobalAccounts` | `/globalGlobalAccounts` | active | [docs](https://docs.hyblockcapital.com/global-global-accounts) |
| `GlobalLimitOrderAverageSize` | `/globalLimitOrderAverageSize` | `/globalLimitOrderAverageSize` | active | [docs](https://docs.hyblockcapital.com/global-limit-order-average-size) |
| `GlobalLimitOrderCount` | `/globalLimitOrderCount` | `/globalLimitOrderCount` | active | [docs](https://docs.hyblockcapital.com/global-limit-order-count-43742585e0) |
| `GlobalLimitOrderCountRatio` | `/globalLimitOrderCountRatio` | `/globalLimitOrderCountRatio` | active | [docs](https://docs.hyblockcapital.com/global-limit-order-count-ratio) |
| `GlobalLiquidationCount` | `/globalLiquidationCount` | `/globalLiquidationCount` | active | [docs](https://docs.hyblockcapital.com/global-liquidation-count) |
| `GlobalLiquidationSize` | `/globalLiquidationSize` | `/globalLiquidationSize` | active | [docs](https://docs.hyblockcapital.com/global-liquidation-size) |
| `GlobalMarketImbalanceIndex` | `/globalMarketImbalanceIndex` | `/globalMarketImbalanceIndex` | active | [docs](https://docs.hyblockcapital.com/global-market-imbalance-index) |
| `GlobalMarketOrderAverageSize` | `/globalMarketOrderAverageSize` | `/globalMarketOrderAverageSize` | active | [docs](https://docs.hyblockcapital.com/global-market-order-average-size) |
| `GlobalMarketOrderCount` | `/globalMarketOrderCount` | `/globalMarketOrderCount` | active | [docs](https://docs.hyblockcapital.com/global-market-order-count) |
| `GlobalMarketOrderCountRatio` | `/globalMarketOrderCountRatio` | `/globalMarketOrderCountRatio` | active | [docs](https://docs.hyblockcapital.com/global-market-order-count-ratio) |
| `GlobalNetLongShort` | `/globalNetLongShort` | `/globalNetLongShort` | active | [docs](https://docs.hyblockcapital.com/global-net-long-short) |
| `GlobalNetLongShortDelta` | `/globalNetLongShortDelta` | `/globalNetLongShortDelta` | active | [docs](https://docs.hyblockcapital.com/global-net-long-short-delta-46528066e0) |
| `GlobalOpenInterestDelta` | `/globalOpenInterestDelta` | `/globalOpenInterestDelta` | active | [docs](https://docs.hyblockcapital.com/global-open-interest-delta) |
| `GlobalParticipationRatio` | `/globalParticipationRatio` | `/globalParticipationRatio` | active | [docs](https://docs.hyblockcapital.com/global-participation-ratio) |
| `GlobalSellVolume` | `/globalSellVolume` | `/globalSellVolume` | active | [docs](https://docs.hyblockcapital.com/global-sell-volume) |
| `GlobalStopLossSize` | `/globalStopLossSize` | `/globalStopLossSize` | active | [docs](https://docs.hyblockcapital.com/global-stop-loss-size-47188386e0) |
| `GlobalTakeProfitSize` | `/globalTakeProfitSize` | `/globalTakeProfitSize` | active | [docs](https://docs.hyblockcapital.com/global-take-profit-size-47188387e0) |
| `GlobalTopTraderAccounts` | `/globalTopTraderAccounts` | `/globalTopTraderAccounts` | active | [docs](https://docs.hyblockcapital.com/global-top-trader-accounts) |
| `GlobalTopTraderPositions` | `/globalTopTraderPositions` | `/globalTopTraderPositions` | active | [docs](https://docs.hyblockcapital.com/global-top-trader-positions) |
| `GlobalTradeCount` | `/globalTradeCount` | `/globalTradeCount` | active | [docs](https://docs.hyblockcapital.com/global-trade-count-47188388e0) |
| `GlobalTraderSentimentGap` | `/globalTraderSentimentGap` | `/globalTraderSentimentGap` | active | [docs](https://docs.hyblockcapital.com/global-trader-sentiment-gap) |
| `GlobalTransferOfContracts` | `/globalTransferOfContracts` | `/globalTransferOfContracts` | active | [docs](https://docs.hyblockcapital.com/global-transfer-of-contracts) |
| `GlobalTrueRetailLongShort` | `/globalTrueRetailLongShort` | `/globalTrueRetailLongShort` | active | [docs](https://docs.hyblockcapital.com/global-true-retail-long-short) |
| `GlobalVolumeDelta` | `/globalVolumeDelta` | `/globalVolumeDelta` | active | [docs](https://docs.hyblockcapital.com/global-volume-delta) |
| `GlobalVolumeRatio` | `/globalVolumeRatio` | `/globalVolumeRatio` | active | [docs](https://docs.hyblockcapital.com/global-volume-ratio) |
| `GlobalWhalePositionDominance` | `/globalWhalePositionDominance` | `/globalWhalePositionDominance` | active | [docs](https://docs.hyblockcapital.com/global-whale-position-dominance) |
| `GlobalWhaleRetailDelta` | `/globalWhaleRetailDelta` | `/globalWhaleRetailDelta` | active | [docs](https://docs.hyblockcapital.com/global-whale-retail-delta) |

### Options

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `Bvol` | `/bvol` | `/bvol` | active | [docs](https://docs.hyblockcapital.com/bvol) |
| `Dvol` | `/dvol` | `/dvol` | active | [docs](https://docs.hyblockcapital.com/dvol) |

### Sentiment

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `FearAndGreedIndex` | `/fearAndGreed` | `/fearAndGreed` | active | [docs](https://docs.hyblockcapital.com/fear-and-greed-index) |
| `LeaderboardNotionalProfit` | `/leaderboardNotionalProfit` | `/leaderboardNotionalProfit` | decommissioned upstream (HTTP 410) | [docs](https://docs.hyblockcapital.com/leaderboard-notional-profit-43809283e0) |
| `LeaderboardROEProfit` | `/leaderboardROEProfit` | `/leaderboardROEProfit` | decommissioned upstream (HTTP 410) | [docs](https://docs.hyblockcapital.com/leaderboard-roe-profit-43809284e0) |
| `MarginLendingRatio` | `/marginLendingRatio` | `/marginLendingRatio` | active | [docs](https://docs.hyblockcapital.com/margin-lending-ratio) |
| `StablecoinPremiumP2P` | `/stablecoinPremiumP2P` | `/stablecoinPremiumP2P` | active | [docs](https://docs.hyblockcapital.com/premium-p2p) |
| `Twitter` | `/twitter` | `/twitter` | active | [docs](https://docs.hyblockcapital.com/twitter) |
| `UserBotRatio` | `/userBotRatio` | `/userBotRatio` | decommissioned upstream (HTTP 410) | [docs](https://docs.hyblockcapital.com/user-bot-ratio-43809285e0) |
| `WBTCMintBurn` | `/wbtcMintBurn` | `/wbtcMintBurn` | active | [docs](https://docs.hyblockcapital.com/wbtc-mint-burn) |

### Liquidity

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `AnchoredLiquidationLevelsCount` | `/anchoredLiqLevelsCount` | `/liqLevelsCount` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-liquidation-levels-count) |
| `AnchoredLiquidationLevelsSize` | `/anchoredLiqLevelsSize` | `/liqLevelsSize` | deprecated compatibility wrapper | [docs](https://docs.hyblockcapital.com/anchored-liquidation-levels-size) |
| `CumulativeLiqLevel` | `/cumulativeLiqLevel` | `/cumulativeLiqLevel` | active | [docs](https://docs.hyblockcapital.com/cumulative-liq-level) |
| `Liquidation` | `/liquidation` | `/liquidation` | active | [docs](https://docs.hyblockcapital.com/liquidation) |
| `LiquidationHeatmap` | `/liquidationHeatmap` | `/liquidationHeatmap` | active | [docs](https://docs.hyblockcapital.com/liquidation-heatmap) |
| `LiquidationLevels` | `/liquidationLevels` | `/liquidationLevels` | active | [docs](https://docs.hyblockcapital.com/liquidation-levels) |
| `LiquidationLevelsCount` | `/liqLevelsCount` | `/liqLevelsCount` | active | [docs](https://docs.hyblockcapital.com/liquidation-levels-count) |
| `LiquidationLevelsSize` | `/liqLevelsSize` | `/liqLevelsSize` | active | [docs](https://docs.hyblockcapital.com/liquidation-levels-size) |
| `LiquidationLevelsTradingView` | `/liquidationLevelsTV` | `/liquidationLevelsTV` | active | [docs](https://docs.hyblockcapital.com/liquidation-levels-trading-view) |
| `SqueezeIntensity` | `/squeezeIntensity` | `/squeezeIntensity` | active | [docs](https://docs.hyblockcapital.com/squeeze-intensity) |
| `TopTraderAverageLeverageDelta` | `/averageLeverageDelta` | `/averageLeverageDelta` | active | [docs](https://docs.hyblockcapital.com/top-trader-average-leverage-delta) |
| `TopTraderAverageLeverageUsed` | `/averageLeverageUsed` | `/averageLeverageUsed` | active | [docs](https://docs.hyblockcapital.com/top-trader-average-leverage-used) |
| `TopTraderMarginUsed` | `/topTraderMarginUsed` | `/topTraderMarginUsed` | active | [docs](https://docs.hyblockcapital.com/top-trader-margin-used) |
| `TopTraderMarginUsedDelta` | `/topTraderMarginUsedDelta` | `/topTraderMarginUsedDelta` | active | [docs](https://docs.hyblockcapital.com/top-trader-margin-used-delta) |

### Profile Tool

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `ProfilesToolData` | `/profilesTool` | `/profilesTool` | active | [docs](https://docs.hyblockcapital.com/profiles-tool-data) |

### Position Heatmap

| SDK method | Documented path | Runtime request | Status | Documentation |
| --- | --- | --- | --- | --- |
| `NetPositionsHeatmapData` | `/positionHeatmap` | `/positionHeatmap` | active | [docs](https://docs.hyblockcapital.com/net-positions-heatmap-data) |


## Examples

Runnable programs are in [`examples/`](examples):

- [`examples/basic`](examples/basic/main.go) — environment-key client, ping, catalog;
- [`examples/oi`](examples/oi/main.go) — three months of open interest with pagination;
- [`examples/heatmap`](examples/heatmap/main.go) — liquidation heatmap.

## Development and verification

```bash
go build ./...
go vet ./...
test -z "$(gofmt -l .)"
go test -race -covermode=atomic -coverprofile=coverage.out ./...
```

The test suite uses `httptest.Server` mocks and covers endpoint wiring, authentication headers, parameter validation, typed decoding, error statuses, retries, pagination, and concurrent use.

### Continuous integration and security

- [CI](.github/workflows/ci.yml) checks formatting, runs `go vet` and race-enabled tests, and builds the SDK on Go 1.22 and the latest stable Go release. Live API tests are disabled in CI.
- [Codecov](https://codecov.io/gh/tigusigalpa/hyblock-go) receives the coverage report from the stable Go job. [Coverage configuration](codecov.yml) excludes standalone example programs from the SDK's coverage metric.
- [CodeQL](.github/workflows/codeql.yml) scans the Go code for vulnerabilities on pushes to `main`, pull requests targeting `main`, and weekly.
- [Dependabot](.github/dependabot.yml) checks Go modules and GitHub Actions for updates weekly.

To publish coverage, enable the repository in Codecov and add its upload token as the GitHub Actions repository secret `CODECOV_TOKEN` (or enable tokenless uploads for an eligible public repository). A Codecov upload error does not fail the test job. CodeQL requires GitHub code scanning to be available for the repository; use advanced setup for the supplied workflow.

The machine-readable endpoint snapshot used to generate the implementation is stored at [`internal/spec/endpoints.json`](internal/spec/endpoints.json).

The endpoint contract test checks every snapshot operation's method signature,
route, required/optional query parameters, documented examples, and
decommissioned status. The snapshot contains request metadata and response
schema names; it does not contain the full response schemas or a regeneration
tool. Update the typed response models and fixtures alongside any upstream
schema change.

The normal test suite uses local HTTP mocks. To explicitly verify a real
connection, set `HYBLOCK_API_KEY` in your environment and opt in to the live
smoke test (three API requests: ping, catalog and open interest):

```bash
HYBLOCK_LIVE_TEST=1 go test -run '^TestLiveAPI$' -v
```

In PowerShell:

```powershell
$env:HYBLOCK_LIVE_TEST = '1'
go test -run '^TestLiveAPI$' -v
Remove-Item Env:HYBLOCK_LIVE_TEST
```

Live tests require an eligible subscription/key and consume quota; they are
skipped by default.

## Contributing

Issues and pull requests are welcome at [github.com/tigusigalpa/hyblock-go](https://github.com/tigusigalpa/hyblock-go). Please keep the zero-dependency constraint, add table-driven tests for behavior changes, and run the verification commands above before opening a PR.

## Author

**Igor Sazonov** — [github.com/tigusigalpa](https://github.com/tigusigalpa) — [sovletig@gmail.com](mailto:sovletig@gmail.com)

## License

[MIT](LICENSE) © Igor Sazonov
