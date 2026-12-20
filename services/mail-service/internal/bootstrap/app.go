package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"temp-mail/mail-service/internal/config"
)

func AppRun() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	mailboxClient, err := InitMailboxClient(cfg)
	if err != nil {
		return fmt.Errorf("create mailbox grpc client: %w", err)
	}
	defer mailboxClient.Close()

	producer := InitKafkaProducer(cfg)
	defer producer.Close()

	server := InitSMTPServer(cfg, mailboxClient, producer)

	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("SMTP server started", "addr", cfg.SMTPAddr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil {
			return fmt.Errorf("SMTP server: %w", err)
		}
	case <-stopCtx.Done():
		slog.Info("shutting down SMTP server")

		if err := server.Close(); err != nil {
			return fmt.Errorf("close SMTP server: %w", err)
		}
	}

	slog.Info("mail-service stopped")
	return nil
}
