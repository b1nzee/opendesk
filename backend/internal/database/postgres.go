package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connection to the Postgres database failed: %w", err)
	}

	pingErr := pool.Ping(ctx)
	if pingErr != nil {
		pool.Close()
		return nil, fmt.Errorf("error pinging the Postgres database: %w", pingErr)
	}

	return pool, nil
}
