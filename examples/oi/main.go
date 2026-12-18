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
		hyblock.WithRateLimit(hyblock.AdvancedRateLimitRPM, hyblock.AdvancedRateLimitBurst),
	)
	if err != nil {
		log.Fatal(err)
	}

	end := time.Now().UTC().Truncate(24 * time.Hour)
	start := end.AddDate(0, -3, 0)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	candles, err := client.FetchAllOpenInterest(ctx, hyblock.OpenInterestParams{
		Coin:          "BTC",
		Exchange:      hyblock.Ptr(hyblock.Exchange("binance_perp_stable")),
		Timeframe:     hyblock.Timeframe1d,
		StartTime:     hyblock.UnixSeconds(start),
		EndTime:       hyblock.UnixSeconds(end),
		AdvanceFilter: hyblock.Ptr(hyblock.AdvanceFilterNone),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("fetched %d daily open-interest candles\n", len(candles))
	if len(candles) > 0 {
		last := candles[len(candles)-1]
		fmt.Printf("last: date=%s close=%.2f\n", last.OpenDate.Time().Format("2006-01-02"), last.Close)
	}
}
