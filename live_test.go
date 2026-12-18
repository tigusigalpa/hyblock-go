package hyblock

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLiveAPI is opt-in because it uses a real key and consumes API quota.
// The ordinary test suite must remain offline and deterministic.
func TestLiveAPI(t *testing.T) {
	if testing.Short() || os.Getenv("HYBLOCK_LIVE_TEST") != "1" {
		t.Skip("set HYBLOCK_LIVE_TEST=1 and HYBLOCK_API_KEY to run the live smoke test")
	}
	client, err := NewClientFromEnv(
		WithRateLimit(FreeRateLimitRPM, FreeRateLimitBurst),
		WithRetry(1, DefaultBaseDelay),
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	status, err := client.Ping(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(status) != "success" {
		t.Fatal("unexpected health check response")
	}

	catalog, err := client.Catalog(ctx, CatalogParams{EndpointName: Ptr("klines")})
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Data) == 0 {
		t.Fatal("empty catalog")
	}

	oi, err := client.OpenInterest(ctx, OpenInterestParams{
		Coin:      "BTC",
		Exchange:  Ptr(Exchange("binance_perp_stable")),
		Timeframe: Timeframe1h,
		Limit:     Ptr(5),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(oi.Data) == 0 {
		t.Fatal("empty open-interest series")
	}
	for _, candle := range oi.Data {
		if candle.OpenDate <= 0 {
			t.Fatal("missing or invalid candle timestamp")
		}
	}
}
