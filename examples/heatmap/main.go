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
		hyblock.WithRateLimit(hyblock.ProfessionalRateLimitRPM, hyblock.ProfessionalRateLimitBurst),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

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

	fmt.Printf("liquidation buckets: %d\n", len(heatmap.Data))
	for i, level := range heatmap.Data {
		if i == 5 {
			break
		}
		fmt.Printf("%s %.0f-%.0f size=%.2f time=%s\n", level.Side, level.StartingPrice, level.EndingPrice, level.Size, level.Timestamp.Time())
	}
}
