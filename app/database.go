package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newDatabasePool(ctx context.Context) (*pgxpool.Pool, error) {
	// Read database connection settings from an environment variable.
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	// Parse the connection configuration.
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Limit concurrent database connections.
	config.MaxConns = 10

	// Create the connection pool.
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	// Verify that PostgreSQL is reachable.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return pool, nil
}

func newDatabasePoolWithRetry(ctx context.Context) (*pgxpool.Pool, error) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		pool, err := newDatabasePool(ctx)
		if err == nil {
			return pool, nil
		}

		fmt.Println("Database connection failed. Retrying:", err)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf(
				"database connection failed after retries: %w",
				ctx.Err(),
			)
		case <-ticker.C:
			// Try connecting again.
		}
	}
}
