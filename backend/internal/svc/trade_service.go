package svc

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TradeService struct {
	db *pgxpool.Pool
}

func NewTradeService(db *pgxpool.Pool) *TradeService {
	return &TradeService{db: db}
}

type TradeItem struct {
	ID         string
	Symbol     string
	Price      float64
	Qty        float64
	BuyOrderID string
	SellOrderID string
	CreatedAt  time.Time
}

func (s *TradeService) ListRecent(ctx context.Context, symbol string, limit int) ([]TradeItem, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, symbol, price, qty, buy_order_id, sell_order_id, created_at
		FROM trades
		WHERE symbol=$1
		ORDER BY created_at DESC
		LIMIT $2
	`, symbol, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TradeItem
	for rows.Next() {
		var it TradeItem
		if err := rows.Scan(&it.ID, &it.Symbol, &it.Price, &it.Qty, &it.BuyOrderID, &it.SellOrderID, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}