package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"temp-mail/core-service/internal/config"
	"temp-mail/core-service/migrations"
)

func AppRun(cfg config.Config) error {
	initCtx := context.Background()
	initCtx, cancelInit := context.WithCancel(initCtx)
	defer cancelInit()

	postgresPool := InitPGStorage(initCtx, cfg)
	defer postgresPool.Close()

	migrate(cfg)

	redisClient := InitRedisStorage(initCtx, cfg)
	defer redisClient.Close()

	userService := InitUserService(postgresPool)
	letterService := InitLetterService(postgresPool)
	mailboxService, mailboxStorage := InitMailboxService(redisClient)

	mailboxTTL, err := time.ParseDuration(cfg.Mail.MailboxTTL)
	if err != nil {
		return fmt.Errorf("invalid mailbox TTL: %w", err)
	}

	mailboxAPI := InitMailboxAPI(
		userService,
		letterService,
		mailboxService,
		mailboxStorage,
		cfg.Mail.Domain,
		mailboxTTL,
	)

	consumer := InitKafkaConsumer(cfg, letterService)
	defer consumer.Close()

	return runServers(mailboxAPI, consumer, cfg)
}

func migrate(cfg config.Config) error {
	if err := migrations.Run(cfg); err != nil {
		return fmt.Errorf("run database migrations: %w", err)
	}
	slog.Info("database migrations applied")

	return nil
}
