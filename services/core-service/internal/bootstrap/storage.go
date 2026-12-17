package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	redisclient "github.com/redis/go-redis/v9"

	"temp-mail/core-service/internal/config"
	"temp-mail/core-service/internal/storage/postgres"
	redisstorage "temp-mail/core-service/internal/storage/redis"
)

func InitPGStorage(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	pool, err := postgres.NewPool(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("initialize postgres: %w", err)
	}
	return pool, nil
}

func InitRedisStorage(ctx context.Context, cfg config.Config) (*redisclient.Client, error) {
	client, err := redisstorage.NewClient(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return nil, fmt.Errorf("initialize redis: %w", err)
	}
	return client, nil
}
