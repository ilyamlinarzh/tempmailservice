package bootstrap

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	redisclient "github.com/redis/go-redis/v9"

	"temp-mail/core-service/internal/config"
	"temp-mail/core-service/internal/storage/postgres"
	redisstorage "temp-mail/core-service/internal/storage/redis"
)

func InitPGStorage(ctx context.Context, cfg config.Config) *pgxpool.Pool {
	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		cfg.Postgres.User, cfg.Postgres.Password, cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.DB)
	pool, err := postgres.NewPool(ctx, connectionString)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
		panic(err)
	}
	return pool
}

func InitRedisStorage(ctx context.Context, cfg config.Config) *redisclient.Client {
	client, err := redisstorage.NewClient(ctx, cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
		panic(err)
	}
	return client
}
