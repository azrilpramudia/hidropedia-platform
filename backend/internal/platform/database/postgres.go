package database

import (
	"context"
	"fmt"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(cfg config.Config) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL configuration")
	}
	poolConfig.MinConns = cfg.DBMinConns
	poolConfig.MaxConns = cfg.DBMaxConns
	poolConfig.ConnConfig.ConnectTimeout = cfg.DBConnectTimeout
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL connection pool")
	}
	return pool, nil
}
