# Hyblock Golang Client/SDK/Library

![Hyblock Go — Go SDK for Hyblock Capital](https://i.postimg.cc/q7BVW4YL/hyblock-go-golang-hero-github.jpg)

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.22-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![CI](https://github.com/tigusigalpa/hyblock-go/actions/workflows/ci.yml/badge.svg)](https://github.com/tigusigalpa/hyblock-go/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/gh/tigusigalpa/hyblock-go/graph/badge.svg)](https://codecov.io/gh/tigusigalpa/hyblock-go)
[![CodeQL](https://github.com/tigusigalpa/hyblock-go/actions/workflows/codeql.yml/badge.svg)](https://github.com/tigusigalpa/hyblock-go/actions/workflows/codeql.yml)
[![Dependabot](https://img.shields.io/badge/Dependabot-configured-025E8C?logo=dependabot&logoColor=white)](.github/dependabot.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/tigusigalpa/hyblock-go.svg)](https://pkg.go.dev/github.com/tigusigalpa/hyblock-go)

**A Go client for crypto market data from [Hyblock Capital](https://hyblockcapital.com).**

hyblock-go gives you a straightforward way to fetch derivatives, order-flow, order-book and liquidation data from the [Hyblock Capital API v2](https://docs.hyblockcapital.com/), without writing your own HTTP client, authentication code or JSON decoders.

Whether you are putting together a market dashboard, collecting historical data for research, or building a service that monitors several exchanges, you can work with ordinary Go structs and a single, reusable client. The SDK handles the HTTP plumbing so that your application can focus on the data.

[Getting started](#quickstart) · [Market data examples](#market-data-examples) · [Historical data](#pagination-and-long-history) · [Error handling](#errors-and-retries) · [Endpoint reference](#endpoint-coverage) · [Go package documentation](https://pkg.go.dev/github.com/tigusigalpa/hyblock-go)

## What can you do with it?

Hyblock Capital provides data about market activity and positioning across supported crypto exchanges. Here are a few ways you might use the SDK:

| What you are building | Data you can request |
| --- | --- |
| A market overview or monitoring dashboard | OHLC candles, open interest, funding rates and long/short accounts |
| An order-flow research tool | Volume delta, trade counts, order sizes and premium indicators |
| A liquidity or order-book dashboard | Bid/ask data, spread, imbalance and liquidation levels |
| A liquidation heatmap visualization | Price ranges, liquidation-side values and heatmap sizes |
| A historical dataset for analytics and backtesting | Paginated time series with timestamps and exchange metadata |
| A cross-exchange market monitor | Aggregated order flow, funding, positioning and global metrics |

This is a **market data SDK**, not an exchange trading client. It retrieves information from Hyblock; it does not place orders, manage exchange accounts or provide trading recommendations.

## Features

- **Typed API requests and responses.** Work with endpoint-specific parameter structs rather than assembling query strings by hand. Optional fields are represented by pointers.
- **123 documented API operations.** Includes active endpoints, compatibility wrappers for deprecated endpoints and explicitly identified decommissioned operations. See [the full endpoint reference](#endpoint-coverage).
- **Zero third-party Go dependencies.** The library is built on the standard library and runs on Go 1.22 and newer.
- **One concurrency-safe client.** Reuse the same client across goroutines; authentication, request timeouts and the rate limiter are handled centrally.
- **Context-aware requests.** Cancel slow requests, set a deadline for a backfill, or stop fetching when a service shuts down.
- **Retries and rate limiting.** Automatic retry of selected HTTP errors, support for `Retry-After` and configurable request limits for different subscriptions.
- **Historical data helpers.** Fetch a complete supported time range or process one page at a time instead of loading everything into memory.
- **Useful errors and metadata.** Inspect API errors with `errors.Is` and `errors.As`, and see which exchanges were actually included in a response.

## Installation

You will need Go 1.22 or later and a Hyblock API key. In an existing Go module, install the SDK with:

```bash
go get github.com/tigusigalpa/hyblock-go
```

```go
import hyblock "github.com/tigusigalpa/hyblock-go"
```

Starting a new project? Run `go mod init example.com/market-data` first. The package is named `hyblock`, and the import path above is the canonical Go module path.

## Quickstart

### 1. Configure your API key

Obtain an API key from your Hyblock account and set it in the environment. Keep real credentials out of source code and version control.

```bash
export HYBLOCK_API_KEY="your-api-key"
```

On Windows PowerShell:

```powershell
$env:HYBLOCK_API_KEY = "your-api-key"
```

### 2. Make your first request

Let's fetch an hourly open-interest series for BTC on a single exchange. Open interest describes the outstanding derivatives contracts; this example simply retrieves the API's data and prints the OHLC values.

Save this as `main.go`:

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

    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    status, err := client.Ping(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("API health:", status)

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
        fmt.Printf("%s OI: open=%g high=%g low=%g close=%g\n",
            candle.OpenDate.Time().Format(time.RFC3339),
            candle.Open, candle.High, candle.Low, candle.Close)
    }
    fmt.Println("Exchanges used:", resp.Metadata.Exchanges)
    fmt.Println("Unsupported exchanges:", resp.Metadata.UnsupportedExchanges)
}
```

Run it:

```bash
go run .
```

You should see a health response, the returned open-interest candles, and the exchange metadata. The number of records and values depend on availability and your subscription. The example uses the Free rate limit as a starting point; choose the appropriate limit for your own plan.

### 3. Understand the basic request pattern

Almost every typed endpoint follows the same pattern:

1. Construct the corresponding request parameters, such as `OpenInterestParams` or `LiquidationHeatmapParams`.
2. Call the method with a context.
3. Check the error before accessing the response, and then read `Data` and, where available, `Metadata`.

The `hyblock.Ptr` helper makes optional values easy to set. For example, `hyblock.Ptr(5)` produces the pointer required by `Limit`. Leave an optional field unset when you want the API to use its default. Some endpoints require an exchange, while others accept an optional exchange list.

The client sends the key in the `x-api-key` header. You may also pass a key explicitly with `NewClient` when you load it from a secrets manager; an empty key results in `ErrMissingAPIKey`. The legacy OAuth2 token flow is deprecated and intentionally not implemented.

## Market data examples

The following recipes use the `client` and `ctx` from the quickstart. Paste one recipe at a time into your application after initializing the client. The snippets use `fmt`, `log` and, where needed, `time` from the standard library.

Not every symbol, exchange or metric is available on every plan. Start with the catalog if you are unsure whether a pair is supported. BTC and the exchange IDs below are examples; substitute supported values for your own workload.

### Discover available instruments and history

Before scheduling hundreds of requests, check what the API actually offers. The catalog can be filtered by endpoint, exchange and symbol, and the data-availability endpoint tells you when history begins.

```go
catalog, err := client.Catalog(ctx, hyblock.CatalogParams{
    EndpointName: hyblock.Ptr("klines"),
    Exchange:     hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
})
if err != nil {
    log.Fatal(err)
}
for key, values := range catalog.Data {
    fmt.Println(key, values)
}

availability, err := client.DataAvailability(ctx, hyblock.DataAvailabilityParams{
    EndpointName: "klines",
    Exchange:     hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Coin:         hyblock.Ptr(hyblock.Coin("BTC")),
})
if err != nil {
    log.Fatal(err)
}
for _, item := range availability.Data {
    fmt.Println(item.Symbol, item.Exchange, item.AvailabilityFrom)
}
```

Need to know the accepted parameters of an endpoint? `client.EndpointInfo(ctx, hyblock.EndpointInfoParams{EndpointName: "klines"})` returns the endpoint's metadata, including its path, exchanges and parameter definitions. Endpoint names are the registered API names (for example, `klines`), not necessarily the Go method names.

### Fetch OHLC price candles

Price history is a useful time axis for combining other market metrics. Here we request a bounded window of 15-minute candles, with the most recent unfinished interval excluded from the requested bounds.

```go
end := time.Now().UTC().Truncate(15 * time.Minute).Add(-15 * time.Minute)
start := end.Add(-19 * 15 * time.Minute)

prices, err := client.Kline(ctx, hyblock.KlineParams{
    Coin:      "BTC",
    Exchange:  "binance_perp_stable",
    Timeframe: hyblock.Timeframe15m,
    StartTime: hyblock.UnixSeconds(start),
    EndTime:   hyblock.UnixSeconds(end),
    Limit:     hyblock.Ptr(20),
    Sort:      hyblock.Ptr(hyblock.SortAsc),
})
if err != nil {
    log.Fatal(err)
}

for _, candle := range prices.Data {
    fmt.Printf("%s O=%g H=%g L=%g C=%g\n",
        candle.OpenDate.Time().Format(time.RFC3339),
        candle.Open, candle.High, candle.Low, candle.Close)
}
```

`Kline` returns price OHLC data. `OpenInterest` uses the same candle shape, but its values represent open interest rather than asset prices. When joining different data series, align them using the UTC open timestamp instead of assuming their slice indices match.

### Track changes in open interest across exchanges

Use `OpenInterestDelta` when you need the change in open interest instead of its OHLC series. Some endpoints allow several exchanges in a single request; `JoinExchanges` builds the comma-separated identifier for you.

```go
exchanges := hyblock.JoinExchanges(
    "binance_perp_stable",
    "bybit_perp_stable",
)

delta, err := client.OpenInterestDelta(ctx, hyblock.OpenInterestDeltaParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(exchanges),
    Timeframe: hyblock.Timeframe1h,
    Limit:     hyblock.Ptr(20),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range delta.Data {
    fmt.Println(row.OpenDate.Time(), row.OpenInterestDelta)
}
fmt.Println("Included:", delta.Metadata.Exchanges)
fmt.Println("Unsupported:", delta.Metadata.UnsupportedExchanges)
```

The response represents the API's series for the requested exchange selection, not a separate list of values per exchange. Inspect metadata before labeling aggregated data. Request exchanges individually when you need exchange-by-exchange observations.

### Read funding rates and long/short account data

Funding and account ratios describe different aspects of derivatives markets. Use the corresponding typed methods instead of treating them as interchangeable metrics.

```go
funding, err := client.FundingRate(ctx, hyblock.FundingRateParams{
    Coin:            "BTC",
    Exchange:        hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe:       hyblock.Timeframe1h,
    Limit:           hyblock.Ptr(20),
    AggregationType: hyblock.Ptr("average"),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range funding.Data {
    fmt.Printf("%s funding=%g indicative=%g\n",
        row.OpenDate.Time(), row.FundingRate, row.IndicativeFundingRate)
}

accounts, err := client.GlobalAccounts(ctx, hyblock.GlobalAccountsParams{
    Coin:      "BTC",
    Exchange:  "binance_perp_stable",
    Timeframe: hyblock.Timeframe1h,
    Limit:     hyblock.Ptr(20),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range accounts.Data {
    fmt.Println(row.OpenDate.Time(), row.LongPct, row.ShortPct, row.LSRatio)
}
```

These are the values returned by Hyblock without additional unit conversion by the SDK. Check the endpoint's definitions before converting funding or percentage values for display.

### Work with order flow and anchored volume delta

For applications that analyze executed order flow over a particular window, request volume delta. Set an anchor filter if you need the anchored variant instead of the unfiltered series.

```go
flow, err := client.VolumeDelta(ctx, hyblock.VolumeDeltaParams{
    Coin:          "BTC",
    Exchange:      hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe:     hyblock.Timeframe15m,
    Limit:         hyblock.Ptr(50),
    AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterAnchor1d),
    Bucket:        hyblock.Ptr("all"),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range flow.Data {
    fmt.Println(row.OpenDate.Time(), row.VolumeDelta)
}
```

To fetch the default raw series, omit `AdvanceFilter` or use `hyblock.AdvanceFilterNone`. Where normalization is supported, `hyblock.AdvanceFilterNormalize` requests a 0–100 scale from the API.

### Query the order book

Use `BestBidAsk` for the best bid/ask series and `BidAsk` for the aggregated bid and ask metrics over a specified depth range.

```go
book, err := client.BidAsk(ctx, hyblock.BidAskParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe: hyblock.Timeframe5m,
    Depth:     hyblock.Ptr("0,5"),
    Limit:     hyblock.Ptr(20),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range book.Data {
    fmt.Printf("%s bid=%g ask=%g\n", row.OpenDate.Time(), row.Bid, row.Ask)
}
```

The depth setting is an API-defined range, and supported depth values depend on the endpoint. These are HTTP time-series requests, not a live WebSocket order-book feed.

### Retrieve realized liquidations

If you are building a liquidation history chart, retrieve the observed long and short liquidation metrics with `Liquidation`:

```go
liquidations, err := client.Liquidation(ctx, hyblock.LiquidationParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe: hyblock.Timeframe15m,
    Limit:     hyblock.Ptr(50),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range liquidations.Data {
    fmt.Printf("%s long=%g (%d) short=%g (%d)\n",
        row.OpenDate.Time(),
        row.LongLiquidation, row.LongCount,
        row.ShortLiquidation, row.ShortCount)
}
```

### Build a liquidation heatmap

The heatmap contains price buckets with modeled liquidation levels. Unlike the preceding time series of observed liquidations, these are estimates of potential liquidation activity, not a guarantee of future liquidations.

```go
heatmap, err := client.LiquidationHeatmap(ctx, hyblock.LiquidationHeatmapParams{
    Coin:     "BTC",
    Exchange: hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Lookback: hyblock.Ptr("12h"),
    Leverage: hyblock.Ptr("all"),
    Scaling:  hyblock.Ptr("relative"),
})
if err != nil {
    log.Fatal(err)
}
for _, bucket := range heatmap.Data {
    fmt.Printf("%s %s: %g–%g size=%g\n",
        bucket.Timestamp.Time(), bucket.Side,
        bucket.StartingPrice, bucket.EndingPrice, bucket.Size)
}
```

Each record can be rendered as a price-range cell on a heatmap. With relative scaling, keep the returned sizes on their API-provided scale rather than labeling them as dollar amounts. Several buckets can share a timestamp; handle them as snapshots rather than unique OHLC candles.

### Read market-wide aggregate metrics

The SDK also exposes global endpoints, which are useful when you want an aggregate market view rather than a single coin. For example, fetch the global open-interest delta category:

```go
global, err := client.GlobalOpenInterestDelta(ctx, hyblock.GlobalOpenInterestDeltaParams{
    Timeframe: hyblock.Timeframe1h,
    Category:  hyblock.Ptr("all_coins"),
    Limit:     hyblock.Ptr(20),
})
if err != nil {
    log.Fatal(err)
}
for _, row := range global.Data {
    fmt.Println(row.OpenDate.Time(), row.OpenInterestDelta)
}
```

Note that this endpoint takes a category, not a `Coin` field. The global and coin-specific endpoints often have related response types but different query parameters. This is one of the reasons the SDK provides a distinct request struct for every operation.

## Configuration

For a long-running collector or backend service, configure the client once and share it across requests. This example uses the Advanced request limit, a 15-second HTTP timeout, and three attempts (including the original request):

```go
client, err := hyblock.NewClientFromEnv(
    hyblock.WithRateLimit(hyblock.AdvancedRateLimitRPM, hyblock.AdvancedRateLimitBurst),
    hyblock.WithTimeout(15*time.Second),
    hyblock.WithRetry(3, 500*time.Millisecond),
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Configured client: %T\n", client)
```

Choose the rate limit according to the subscription attached to the key. Setting a higher client-side value does not change the provider's limit or unlock endpoints on a different plan.

| Option | Purpose | Default |
| --- | --- | --- |
| `WithHTTPClient` | Supply a custom `*http.Client` (zero timeout falls back to 30 seconds) | 30-second client |
| `WithBaseURL` | Override API base URL, useful for tests | `https://api.hyblockcapital.com/v2` |
| `WithTimeout` | HTTP timeout | 30 seconds |
| `WithRetry` | Maximum attempts and base backoff | 5 attempts, 500 ms |
| `WithMaxRetryDelay` | Cap local exponential backoff (not server `Retry-After`) | 10 seconds |
| `WithRateLimit` | Client-side token bucket `(rpm, burst)` | Professional: 600 rpm, burst 20 |
| `WithLogger` | Optional `Debugf`/`Infof`/`Warnf` logger | no-op |
| `WithUserAgent` | Override user agent | `hyblock-go/<version> (+https://github.com/tigusigalpa/hyblock-go)` |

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

These are the plan limits documented in the API specification used by the SDK. Subscription limits and endpoint access can change, so confirm them against your account. The documented daily cap resets at 00:00 UTC.

The SDK defaults to the Professional client-side limiter. Set `WithRateLimit` for the actual key, using the corresponding pair of constants: `FreeRateLimitRPM` and `FreeRateLimitBurst`, `AdvancedRateLimitRPM` and `AdvancedRateLimitBurst`, or `ProfessionalRateLimitRPM` and `ProfessionalRateLimitBurst`.

The limiter is deliberately lightweight and local to each client. If several services or machines share the same API key, their individual limits do **not** add up to a higher provider quota. Coordinate those workers with a shared external limiter or a quota scheduler. The SDK does not track the daily API cap, and disabling its limiter is mainly useful for local tests.

## Errors and retries

When a request fails, you should be able to decide whether to correct the parameters, check access rights, or defer the request. The SDK exposes both sentinel errors and structured details; you do not need to match substrings in an error message.

| Error | What to check |
| --- | --- |
| `ErrMissingAPIKey` | Make sure `HYBLOCK_API_KEY` is present where the process runs. |
| `ErrUnauthorized` | Check the validity of the configured key. |
| `ErrInvalidInput` | Check the required fields, timeframe, limit, symbol and exchange. |
| `ErrForbidden` | Check whether the endpoint and history range are included in the subscription. |
| `ErrRateLimited` | The provider's rate limit has been hit; inspect `Retry-After` if returned. |
| `ErrGone` | The upstream endpoint has been decommissioned. |
| `ErrServerError` | An upstream 5xx response was returned. |
| `context.Canceled` / `context.DeadlineExceeded` | Stop the work or investigate the operation deadline. |

For example, you can use the following helper in your application (import `errors`, `context`, `log` and the SDK):

```go
func reportAPIError(err error) {
    if err == nil {
        return
    }
    var paramErr *hyblock.ParamError
    var planErr *hyblock.PlanError
    var rateErr *hyblock.RateLimitError
    var apiErr *hyblock.APIError

    switch {
    case errors.Is(err, context.Canceled):
        log.Print("Request canceled")
    case errors.Is(err, context.DeadlineExceeded):
        log.Print("Request deadline exceeded")
    case errors.As(err, &paramErr):
        log.Printf("Invalid %s: %s", paramErr.Field, paramErr.Message)
    case errors.Is(err, hyblock.ErrMissingAPIKey),
        errors.Is(err, hyblock.ErrUnauthorized):
        log.Print("Check HYBLOCK_API_KEY")
    case errors.As(err, &planErr):
        log.Printf("Endpoint unavailable on this plan; required plan: %s", planErr.RequiredPlan)
    case errors.As(err, &rateErr):
        log.Printf("Rate limited; Retry-After: %s", rateErr.APIError.RetryAfter)
    case errors.As(err, &apiErr):
        log.Printf("Hyblock API: HTTP %d (%s): %s",
            apiErr.StatusCode, apiErr.ErrorCode, apiErr.Message)
    default:
        log.Printf("Request failed: %v", err)
    }
}
```

`APIError` also provides `RawBody` and `Retried` for diagnosing failed requests. Avoid writing raw response bodies or credentials to public logs.

### What gets retried?

- retries only HTTP `429`, `500`, `502`, `503`, and `504`;
- never retries `400`, `401`, `403`, or `422`;
- honors `Retry-After` when present;
- otherwise uses exponential backoff with jitter;
- default maximum is 5 attempts including the initial request;
- every attempt respects `context.Context` cancellation and deadlines.

Set a deadline on the context to bound the complete operation, including
rate-limit waits and retry delays. The HTTP client timeout applies to an
individual HTTP request, not the entire retry loop.

### Validate parameters before making a request

The endpoint methods validate required fields and documented parameter ranges automatically. If you are building a configurable collector, you can call the request's `Validate` method explicitly before starting a job:

```go
params := hyblock.OpenInterestParams{
    Coin:      "BTC",
    Timeframe: hyblock.Timeframe("30m"), // not a documented timeframe
    Limit:     hyblock.Ptr(5),
}
if err := params.Validate(); err != nil {
    fmt.Println("Configuration error:", err)
}
```

Client-side validation returns a `*ParamError` without spending API quota. Both local parameter errors and the API's `INVALID_INPUT` error match `errors.Is(err, hyblock.ErrInvalidInput)`.

An explicit response such as `{"data":[]}` is a valid empty time series. A missing, malformed or null data field is an error. When storing historical data, distinguish an empty result from a failed request rather than turning a failed request into a row of zeros.

## Pagination and long history

Most time-series endpoints accept a start time, end time, page limit and sort direction. If you need more data than a single request can return, you can let the SDK advance the time cursor for you. Make sure the requested range is within your plan's available history.

### Download an entire time range

Here is a seven-day hourly open-interest backfill with a page limit of 100. Unlike a single endpoint request, `FetchAllOpenInterest` keeps fetching the remaining pages until it reaches the end of the range or an empty result.

```go
historyCtx, cancelHistory := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancelHistory()

end := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
start := end.AddDate(0, 0, -7)

candles, err := client.FetchAllOpenInterest(historyCtx, hyblock.OpenInterestParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe: hyblock.Timeframe1h,
    StartTime: hyblock.UnixSeconds(start),
    EndTime:   hyblock.UnixSeconds(end),
    Limit:     hyblock.Ptr(100),
})
if err != nil {
    log.Fatal(err)
}
fmt.Println("Fetched candles:", len(candles))
```

### Process large histories page by page

If you are collecting a substantial dataset, a slice containing the entire history may be unnecessary. `Pages[T]` delivers one page to your callback at a time, so you can write it to a database or stream it to a file.

This example writes volume-delta records as newline-delimited JSON to standard output. Add imports for `encoding/json` and `os`; redirect stdout to a file when running the program.

```go
historyCtx, cancelHistory := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancelHistory()

end := time.Now().UTC().Truncate(15 * time.Minute).Add(-15 * time.Minute)
start := end.Add(-24 * time.Hour)

params := hyblock.VolumeDeltaParams{
    Coin:      "BTC",
    Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
    Timeframe: hyblock.Timeframe15m,
    StartTime: hyblock.UnixSeconds(start),
    EndTime:   hyblock.UnixSeconds(end),
    Limit:     hyblock.Ptr(50),
}
if err := params.Validate(); err != nil {
    log.Fatal(err)
}

encoder := json.NewEncoder(os.Stdout)
var writeErr error
err := hyblock.Pages[hyblock.VolumeDeltaResponseDataItem](
    historyCtx, client, "/volumeDelta", params.Values(),
    func(page []hyblock.VolumeDeltaResponseDataItem) bool {
        for _, row := range page {
            if writeErr = encoder.Encode(row); writeErr != nil {
                return false
            }
        }
        return true
    },
)
if err != nil {
    log.Fatal(err)
}
if writeErr != nil {
    log.Fatal(writeErr)
}
```

Returning `false` from the callback stops pagination normally. That is why the example separately checks `writeErr`, rather than treating an aborted file write as a successful backfill. For an in-memory result from another compatible endpoint, use `FetchAll[T](ctx, client, path, params.Values())` after validation.

### A few things to know about pagination

- Choose time bounds aligned to the requested timeframe and set a context deadline appropriate to the number of pages.
- The helpers force ascending order and continue after a short page. Repeated, descending, or out-of-range timestamps produce an error, and the number of page requests is capped at 10,000.
- The helpers expect one record per timestamp. They are not designed for heatmaps, price buckets, or other snapshots with multiple records sharing a timestamp.
- Page helpers return data rows rather than response metadata. Check instrument availability and exchange attribution with typed endpoint calls before relying on an aggregated historical series.
- No historical API is guaranteed to return every possible candle. If completeness matters, check for gaps in your stored timestamps and retry eligible missing ranges.

Since the API normalizes each request independently, pagination with
`advanceFilter=normalize` is rejected. Fetch raw history and normalize the complete series in your application when a consistent scale across the entire range is needed. Individual typed calls still support normalization where documented.

## Request model notes

- Unix timestamps in requests and responses are seconds, not milliseconds. Response timestamp fields use `UnixTime`; call `.Time()` for a UTC `time.Time`.
- The documented timeframes in the API snapshot are `1m`, `5m`, `15m`, `1h`, `4h`, and `1d`. Use the corresponding Go constants, such as `hyblock.Timeframe15m`. A `lookback` of `12h` on a heatmap is a different parameter; it does not make `12h` a valid candle timeframe.
- Standard typed time-series requests accept limits of `5`, `10`, `20`, `50`, `100`, `500`, and `1000`. Use `SortAsc` for older-to-newer or `SortDesc` for newer-to-older results where ordering is supported.
- `advanceFilter=normalize` selects the documented 0–100 normalization; `none` is the default raw-value mode.
- `advanceFilter=anchor_1h`, `anchor_4h`, and `anchor_1d` implement the anchored variants.
- The documentation does not state that `limit` is mutually exclusive with `startTime`/`endTime`; the SDK validates documented values, non-negative Unix timestamps, and `startTime <= endTime` without inventing extra restrictions.
- Some endpoints accept comma-separated exchanges. Use plain strings or `JoinExchanges`.
- `marketTypes` is exposed as a typed string but intentionally not enum-validated globally: the documentation uses `spot`/`perpetuals` for order-book endpoints, while funding/open-interest pages variously document `perp_coin` and `per_coin`. Constants for all documented spellings are provided.
- Exact optional/required parameters are generated per endpoint in `params_generated.go` and validated before network I/O. Open-ended or exchange-dependent vocabularies such as `category` and `member` are passed through rather than hard-coded.

## Integration patterns

### Monitor several instruments with one client

A common pattern for a backend service is to periodically fetch data for a small group of instruments. The client can be shared safely across goroutines, including its rate limiter. Here is a single batch of requests; use it inside a scheduler rather than starting an unbounded loop or one client per coin.

Import `sync` alongside the imports from the quickstart:

```go
coins := []hyblock.Coin{"BTC", "ETH", "SOL"}
var wg sync.WaitGroup

for _, coin := range coins {
    wg.Add(1)
    go func(coin hyblock.Coin) {
        defer wg.Done()
        requestCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
        defer cancel()

        resp, err := client.OpenInterest(requestCtx, hyblock.OpenInterestParams{
            Coin:      coin,
            Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
            Timeframe: hyblock.Timeframe1h,
            Limit:     hyblock.Ptr(5),
        })
        if err != nil {
            log.Printf("%s: %v", coin, err)
            return
        }
        log.Printf("%s: received %d points from %v",
            coin, len(resp.Data), resp.Metadata.Exchanges)
    }(coin)
}
wg.Wait()
```

In a production collector, select supported symbols from the catalog, keep concurrency bounded with a worker pool, and set an outer deadline long enough to accommodate the rate limiter. Store data with its endpoint, coin, exchange selection, timeframe and timestamp so repeated collection runs can update existing records without creating duplicates.

### Make a raw request

Typed methods are preferable whenever the endpoint is already represented by the SDK. If you need access to the original JSON or want to try a new GET endpoint, `Do` uses the same credentials, rate limiting, retry policy and context handling.

Import `net/url` for this example:

```go
body, err := client.Do(ctx, "/openInterest", url.Values{
    "coin":      {"BTC"},
    "exchange":  {"binance_perp_stable"},
    "timeframe": {"1h"},
    "limit":     {"5"},
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(body))
```

Paths are relative to the API base URL; do not include the `/v2` prefix again. Raw requests bypass endpoint-specific parameter validation, so the caller is responsible for constructing valid query values and decoding the response.

### Test your integration without an API key

You do not need to call the real API every time you develop a new metric collector. The client accepts a custom base URL, making it easy to test your application's parsing and error handling against a fake HTTP server.

Put this in `kline_test.go` in the same example project and run `go test`. The numbers in this fixture are deliberately synthetic.

```go
package main

import (
    "context"
    "net/http"
    "net/http/httptest"
    "testing"

    hyblock "github.com/tigusigalpa/hyblock-go"
)

func TestKline(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet || r.URL.Path != "/klines" {
            t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
        }
        if r.Header.Get("x-api-key") != "test-key" {
            t.Error("missing API authentication")
        }
        w.Header().Set("Content-Type", "application/json")
        _, _ = w.Write([]byte(`{"data":[{"openDate":1700000000,"open":100,"high":105,"low":99,"close":103}]}`))
    }))
    defer server.Close()

    client, err := hyblock.NewClient("test-key",
        hyblock.WithBaseURL(server.URL),
        hyblock.WithRateLimit(0, 0), // disable only for this local mock
    )
    if err != nil {
        t.Fatal(err)
    }

    resp, err := client.Kline(context.Background(), hyblock.KlineParams{
        Coin:      "BTC",
        Exchange:  "binance_perp_stable",
        Timeframe: hyblock.Timeframe1h,
        Limit:     hyblock.Ptr(5),
    })
    if err != nil {
        t.Fatal(err)
    }
    if len(resp.Data) != 1 || resp.Data[0].Close != 103 {
        t.Fatalf("unexpected candles: %+v", resp.Data)
    }
}
```

This keeps automated tests deterministic and avoids consuming subscription quota. Reserve live API checks for a small set of explicit smoke tests.

## Deprecated and decommissioned endpoints

Hyblock has deprecated the old anchored endpoints such as `/anchoredCVD` and now documents replacements of the form `/volumeDelta?advanceFilter=anchor_1h|anchor_4h|anchor_1d`. SDK methods such as `AnchoredCVD` are therefore compatibility wrappers around the official replacement endpoints and require an anchor `AdvanceFilter`.

`LeaderboardNotionalProfit`, `LeaderboardROEProfit`, and `UserBotRatio` are decommissioned upstream and currently documented as returning HTTP 410 Gone. The methods exist for completeness, but callers should expect `ErrGone` from the live API.

## Endpoint coverage

The SDK implements **123 operations** in the bundled snapshot of the Hyblock OpenAPI documentation: 110 active operations, 10 compatibility wrappers and 3 decommissioned operations. Each entry links to the official endpoint documentation, which is the best place to confirm current availability, subscription requirements and field definitions. The runtime request path is shown separately where it differs from the original documented path.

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

If you prefer complete, runnable programs rather than individual snippets, clone the repository and try the examples in [`examples/`](examples):

```bash
git clone https://github.com/tigusigalpa/hyblock-go.git
cd hyblock-go
go run ./examples/basic
```

Set `HYBLOCK_API_KEY` first. The examples below use different rate limits and data requests:

| Program | What it demonstrates | Run it |
| --- | --- | --- |
| [Basic](examples/basic/main.go) | Create a client from the environment, ping and inspect the catalog | `go run ./examples/basic` |
| [Open interest](examples/oi/main.go) | Fetch three months of daily open-interest candles with pagination | `go run ./examples/oi` |
| [Liquidation heatmap](examples/heatmap/main.go) | Request a heatmap and print the first price buckets | `go run ./examples/heatmap` |

These are real authenticated API calls. Confirm the subscription has access to the requested endpoint and history, and adjust both the example's rate limit and time range if needed. The ordinary unit tests below do not need an API key.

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
