package data

import (
	"context"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CandleRepo struct {
	db *pgxpool.Pool
}

func NewCandleRepo(db *pgxpool.Pool) *CandleRepo {
	return &CandleRepo{db: db}
}

func (r *CandleRepo) Save(ctx context.Context, symbol string, openTime, closeTime time.Time, openI, highI, lowI, closeI, volumeI int64) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO candles(symbol, interval, open_time, open_i, high_i, low_i, close_i, volume_i, close_time)
		VALUES ($1, '1d', $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (symbol, interval, open_time) DO UPDATE
		SET open_i=$3, high_i=$4, low_i=$5, close_i=$6, volume_i=$7, close_time=$8
	`, symbol, openTime, openI, highI, lowI, closeI, volumeI, closeTime)
	return err
}

func (r *CandleRepo) GetBySymbol(ctx context.Context, symbol string, limit int) ([]map[string]interface{}, error) {
	rows, err := r.db.Query(ctx, `
		SELECT open_time, open_i, high_i, low_i, close_i, volume_i, close_time
		FROM candles
		WHERE symbol=$1 AND interval='1d'
		ORDER BY open_time DESC LIMIT $2
	`, symbol, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var ot, ct time.Time
		var oi, hi, li, ci, vi int64
		if err := rows.Scan(&ot, &oi, &hi, &li, &ci, &vi, &ct); err != nil {
			return nil, err
		}
		results = append(results, map[string]interface{}{
			"openTime":  ot.UnixMilli(),
			"open":      float64(oi) / 1e8,
			"high":      float64(hi) / 1e8,
			"low":       float64(li) / 1e8,
			"close":     float64(ci) / 1e8,
			"volume":    float64(vi) / 1e8,
			"closeTime": ct.UnixMilli(),
		})
	}
	return results, rows.Err()
}