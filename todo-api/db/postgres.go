package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ConnectDB initializes a customized, thread-safe pgx connection pool
func ConnectDB(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	// Parse connection string into pool configuration
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("unable to parse connection config: %w", err)
	}

	// Production pool sizing:
	config.MaxConns = 25                       // Max concurrent open connections
	config.MinConns = 5                        // Min idle connections always kept alive
	config.MaxConnIdleTime = 5 * time.Minute   // Close idle connections after 5m
	config.MaxConnLifetime = 1 * time.Hour     // Refresh old connections every hour
	config.HealthCheckPeriod = 1 * time.Minute // Ping idle connections periodically

	// Create pool with configuration
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify database is reachable
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return pool, nil
}