package svc

import (
	"context"
	"log"
	"time"
)

func StartScheduler(rollup *CandleRollup) {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for range ticker.C {
			ctx := context.Background()
			now := time.Now()
			if err := rollup.FlushIfNewDay(ctx, now); err != nil {
				log.Printf("Error flushing candles: %v", err)
			}
		}
	}()
}