package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpapi "temp-mail/core-service/internal/api/http"
	"temp-mail/core-service/internal/config"
	grpcserver "temp-mail/core-service/internal/grpc"
	"temp-mail/core-service/internal/kafka"
	"temp-mail/core-service/internal/services"
	"temp-mail/core-service/internal/storage/postgres"
	redisstorage "temp-mail/core-service/internal/storage/redis"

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

	initCtx, cancelInit := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancelInit()

	pool, err := postgres.NewPool(initCtx, cfg.PostgresDSN)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}
	defer pool.Close()

	if err := migrations.Run(cfg.PostgresDSN); err != nil {
		return fmt.Errorf("run database migrations: %w", err)
	}
	slog.Info("database migrations applied")

	redisClient, err := redisstorage.NewClient(
		initCtx,
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		return fmt.Errorf("initialize redis: %w", err)
	}
	defer redisClient.Close()

	userStorage := postgres.NewUserStorage(pool)
	letterStorage := postgres.NewLetterStorage(pool)

	userService := services.NewUserService(userStorage)
	letterService := services.NewLetterService(letterStorage)

	mailboxStorage := redisstorage.NewMailboxStorage(redisClient)
	mailboxService := services.NewMailboxService(mailboxStorage)

	mailboxGRPCHandler := grpcserver.NewMailboxServer(mailboxStorage)
	grpcServer := grpcserver.NewServer(mailboxGRPCHandler)

	router := httpapi.NewRouter(
		userService,
		letterService,
		mailboxService,
		cfg.MailDomain,
		cfg.MailboxTTL,
	)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	consumer := kafka.NewConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
		cfg.KafkaGroupID,
		letterService,
	)
	defer consumer.Close()

	appCtx, cancelApp := context.WithCancel(context.Background())
	defer cancelApp()

	serverErrors := make(chan error, 3)
	consumerDone := make(chan struct{})

	go func() {
		slog.Info("HTTP server started", "addr", cfg.HTTPAddr)

		if err := httpServer.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("HTTP server: %w", err)
		}
	}()

	go func() {
		slog.Info("gRPC server started", "addr", cfg.GRPCAddr)

		if err := grpcserver.Run(grpcServer, cfg.GRPCAddr); err != nil {
			serverErrors <- fmt.Errorf("gRPC server: %w", err)
		}
	}()

	go func() {
		defer close(consumerDone)

		slog.Info("Kafka consumer started", "topic", cfg.KafkaTopic)

		if err := consumer.Run(appCtx); err != nil {
			serverErrors <- fmt.Errorf("Kafka consumer: %w", err)
		}
	}()

	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	var runErr error

	select {
	case err := <-serverErrors:
		runErr = err
		cancelApp()
	case <-stopCtx.Done():
		slog.Info("shutting down core-service")
		cancelApp()
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancelShutdown()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		runErr = errors.Join(runErr, fmt.Errorf("shutdown HTTP server: %w", err))
	}

	grpcServer.GracefulStop()

	<-consumerDone

	slog.Info("core-service stopped")

	return runErr
}
