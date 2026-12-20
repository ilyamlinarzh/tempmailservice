package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"temp-mail/core-service/internal/config"
	grpcserver "temp-mail/core-service/internal/grpc"
	"temp-mail/core-service/internal/kafka"
)

func runServers(
	api *grpcserver.MailboxServer,
	consumer *kafka.Consumer,
	cfg config.Config,
) error {
	go func() {
		if err := consumer.Run(context.Background()); err != nil {
			panic(fmt.Errorf("failed to run Kafka consumer: %w", err))
		}
	}()

	go func() {
		if err := runGRPCServer(api, cfg); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %w", err))
		}
	}()

	return runGatewayServer(cfg)
}

func runGRPCServer(
	api *grpcserver.MailboxServer,
	cfg config.Config,
) error {
	listener, err := net.Listen("tcp", cfg.GRPC.Addr)
	if err != nil {
		return err
	}

	server := grpcserver.NewServer(api, api.AuthInterceptor())

	slog.Info("gRPC server listening", "addr", cfg.GRPC.Addr)

	return server.Serve(listener)
}

func runGatewayServer(cfg config.Config) error {
	httpServer, err := newGatewayServer(cfg)
	if err != nil {
		return err
	}

	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	slog.Info("gRPC-Gateway server listening", "addr", cfg.HTTP.Addr)

	go func() {
		if err := httpServer.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			panic(fmt.Errorf("failed to run gateway server: %w", err))
		}
	}()

	<-stopCtx.Done()

	slog.Info("shutting down core-service")

	return shutdownServers(httpServer)
}

func shutdownServers(httpServer *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown gateway: %w", err)
	}

	return nil
}
