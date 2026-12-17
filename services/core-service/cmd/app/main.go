package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"temp-mail/core-service/internal/bootstrap"
	"temp-mail/core-service/internal/config"
	"temp-mail/core-service/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("core-service failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	initCtx, cancelInit := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelInit()

	postgresPool, err := bootstrap.InitPGStorage(initCtx, cfg)
	if err != nil {
		return err
	}
	defer postgresPool.Close()

	if err := migrations.Run(cfg.PostgresDSN); err != nil {
		return fmt.Errorf("run database migrations: %w", err)
	}
	slog.Info("database migrations applied")

	redisClient, err := bootstrap.InitRedisStorage(initCtx, cfg)
	if err != nil {
		return err
	}
	defer redisClient.Close()

	userService := bootstrap.InitUserService(postgresPool)
	letterService := bootstrap.InitLetterService(postgresPool)
	mailboxService, mailboxStorage := bootstrap.InitMailboxService(redisClient)

	mailboxAPI := bootstrap.InitMailboxAPI(
		userService,
		letterService,
		mailboxService,
		mailboxStorage,
		cfg.MailDomain,
		cfg.MailboxTTL,
	)

	consumer := bootstrap.InitKafkaConsumer(cfg, letterService)
	defer consumer.Close()

	return bootstrap.AppRun(mailboxAPI, consumer, cfg)
}
