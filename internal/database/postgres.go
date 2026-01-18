package database

import (
	"context"
	"log"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {
	var ctx context.Context = context.Background()

	var config *pgxpool.Config
	var err error
	config, err = pgxpool.ParseConfig(databaseURL)

	if err != nil {
		slog.Error("Unable to parse DATABASE_URL: %v", "error", err)
		return nil, err
	}

	var pool *pgxpool.Pool
	pool, err = pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		slog.Error("Unable to create connection pool: %v", "error", err)
		return nil, err
	}

	err = pool.Ping(ctx)

	if err != nil {
		slog.Error("Unable to ping database: %v", "error", err)
		pool.Close()
		return nil, err
	}

	log.Println("Successfully connected to PostgreSQL database")
	return pool, nil
}
