// backend/internal/svc/candle_rollup.go
package svc

import (
	"context"
	"sync"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OHLCV struct {
	OpenI, HighI, LowI, CloseI int64
	VolI                        int64
	OpenTime, CloseTime         time.Time
	HasData                     bool
}

type CandleRollup struct {
	mu sync.Mutex
	m  map[string]*OHLCV // symbol -> current day
	db *pgxpool.Pool
}

func NewCandleRollup(db *pgxpool.Pool) *CandleRollup {
	return &CandleRollup{m: make(map[string]*OHLCV), db: db}
}

func (r *CandleRollup) OnTrade(symbol string, priceI, qtyI int64, ts time.Time) {
	r.mu.Lock(); defer r.mu.Unlock()
	dayStart := time.Date(ts.UTC().Year(), ts.UTC().Month(), ts.UTC().Day(), 0,0,0,0, time.UTC)
	dayEnd   := dayStart.Add(24*time.Hour - time.Nanosecond)
	c, ok := r.m[symbol]
	if !ok || (ok && !c.OpenTime.Equal(dayStart)) {
		r.m[symbol] = &OHLCV{
			OpenI: priceI, HighI: priceI, LowI: priceI, CloseI: priceI,
			VolI: qtyI, OpenTime: dayStart, CloseTime: dayEnd, HasData: true,
		}
		return
	}
	if priceI > c.HighI { c.HighI = priceI }
	if priceI < c.LowI  { c.LowI  = priceI }
	c.CloseI = priceI
	c.VolI  += qtyI
	c.HasData = true
}

func (r *CandleRollup) FlushIfNewDay(ctx context.Context, now time.Time) error {
	r.mu.Lock(); defer r.mu.Unlock()
	now = now.UTC()
	for sym, c := range r.m {
		if c.HasData && now.After(c.CloseTime) {
			_, err := r.db.Exec(ctx, `
			  INSERT INTO candles(symbol, interval, open_time, open_i, high_i, low_i, close_i, volume_i, close_time)
			  VALUES ($1,'1d',$2,$3,$4,$5,$6,$7,$8)
			  ON CONFLICT (symbol, interval, open_time) DO UPDATE
			  SET open_i=$3, high_i=$4, low_i=$5, close_i=$6, volume_i=$7, close_time=$8
			`, sym, c.OpenTime, c.OpenI, c.HighI, c.LowI, c.CloseI, c.VolI, c.CloseTime)
			if err != nil { return err }
			delete(r.m, sym)
		}
	}
	return nil
}
