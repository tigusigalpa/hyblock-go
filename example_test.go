package hyblock_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	hyblock "github.com/tigusigalpa/hyblock-go"
)

// ExampleNewClient shows the standard way to construct a client. In production
// prefer NewClientFromEnv with HYBLOCK_API_KEY instead of hard-coding a key.
func ExampleNewClient() {
	client, err := hyblock.NewClient("your-api-key", hyblock.WithRateLimit(hyblock.FreeRateLimitRPM, hyblock.FreeRateLimitBurst))
	if err != nil {
		panic(err)
	}
	_ = client
}

// ExampleClient_OpenInterest fetches one open-interest candle from a mock API.
func ExampleClient_OpenInterest() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"openDate":1700000000,"open":1,"high":2,"low":0.5,"close":1.5}],"metadata":{"exchanges":["binance_perp_stable"],"unsupportedExchanges":[]}}`))
	}))
	defer server.Close()

	client, err := hyblock.NewClient("test-key", hyblock.WithBaseURL(server.URL), hyblock.WithRateLimit(0, 0))
	if err != nil {
		panic(err)
	}
	resp, err := client.OpenInterest(context.Background(), hyblock.OpenInterestParams{
		Coin:      "BTC",
		Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
		Timeframe: hyblock.Timeframe1h,
		Limit:     hyblock.Ptr(5),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Data[0].Close)
	// Output: 1.5
}

// ExampleClient_Ping checks API availability.
func ExampleClient_Ping() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("success"))
	}))
	defer server.Close()

	client, err := hyblock.NewClient("test-key", hyblock.WithBaseURL(server.URL), hyblock.WithRateLimit(0, 0))
	if err != nil {
		panic(err)
	}
	status, err := client.Ping(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(status)
	// Output: success
}

// ExampleClient_FetchAllOpenInterest shows bounded pagination over a custom
// time range. It has no Output comment because the live API response is
// time-dependent.
func ExampleClient_FetchAllOpenInterest() {
	client := exampleAPIClient()
	end := time.Now().UTC().Truncate(24 * time.Hour)
	start := end.AddDate(0, -3, 0)
	candles, err := client.FetchAllOpenInterest(context.Background(), hyblock.OpenInterestParams{
		Coin:      "BTC",
		Exchange:  hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
		Timeframe: hyblock.Timeframe1d,
		StartTime: hyblock.UnixSeconds(start),
		EndTime:   hyblock.UnixSeconds(end),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("fetched candles:", len(candles))
}
