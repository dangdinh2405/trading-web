package data

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/dangdinh2405/trading-web/backend/internal/matching"
)

type OrderRepo struct {
	db *pgxpool.Pool
}

func NewOrderRepo(db *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) Save(ctx context.Context, o *matching.Order) error {
	side := "buy"
	if o.Side == matching.Sell {
		side = "sell"
	}
	ordType := "limit"
	if o.Type == matching.Market {
		ordType = "market"
	}
	price := float64(o.PriceI) / 1e8
	qty := float64(o.QtyI) / 1e8
	
	_, err := r.db.Exec(ctx, `
		INSERT INTO orders(id, user_id, symbol, side, type, price, qty, status)
		VALUES ($1, $2, $3, $4::order_side, $5::order_type, $6, $7, 'accepted')
		ON CONFLICT (id) DO UPDATE SET status='accepted'
	`, o.ID, o.UserID, o.Symbol, side, ordType, price, qty)
	return err
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, orderID string, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE orders SET status=$1::order_status WHERE id=$2`, status, orderID)
	return err
}