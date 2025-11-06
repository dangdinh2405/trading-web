package data

import (
	"context"
	"fmt"
	"os"
	"github.com/jackc/pgx/v5/pgxpool"
)

var globalPool *pgxpool.Pool

func NewPool(ctx context.Context) (*pgxpool.Pool, error) {
	if globalPool != nil {
		return globalPool, nil
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/trading?sslmode=disable"
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	globalPool = pool
	return pool, nil
}

func GetPool() *pgxpool.Pool {
	return globalPool
}