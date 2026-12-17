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
		hyblock.WithTimeout(15*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	status, err := client.Ping(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("health:", status)

	catalog, err := client.Catalog(ctx, hyblock.CatalogParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("catalog entries: %d\n", len(catalog.Data))
}
