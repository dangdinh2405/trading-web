package data

import (
	"context"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TradeRepo struct {
	db *pgxpool.Pool
}

func NewTradeRepo(db *pgxpool.Pool) *TradeRepo {
	return &TradeRepo{db: db}
}

func (r *TradeRepo) Save(ctx context.Context, symbol string, priceI, qtyI int64, buyOrderID, sellOrderID string, ts time.Time) error {
	price := float64(priceI) / 1e8
	qty := float64(qtyI) / 1e8
	
	_, err := r.db.Exec(ctx, `
		INSERT INTO trades(symbol, price, qty, buy_order_id, sell_order_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, symbol, price, qty, buyOrderID, sellOrderID, ts)
	return err
}