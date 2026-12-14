package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"temp-mail/mail-service/internal/config"
	grpcclient "temp-mail/mail-service/internal/grpc"
	"temp-mail/mail-service/internal/kafka"
	smtpserver "temp-mail/mail-service/internal/smtp"
)

func main() {
	if err := run(); err != nil {
		slog.Error("mail-service failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	mailboxClient, err := grpcclient.NewMailboxClient(cfg.CoreGRPCAddr)
	if err != nil {
		return fmt.Errorf("create mailbox grpc client: %w", err)
	}
	defer mailboxClient.Close()

	producer := kafka.NewProducer(
		cfg.KafkaBrokers,
		cfg.KafkaTopic,
	)
	defer producer.Close()

	backend := smtpserver.NewBackend(
		mailboxClient,
		producer,
	)

	server := smtpserver.NewServer(
		cfg.SMTPAddr,
		cfg.MailDomain,
		backend,
	)

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("SMTP server started", "addr", cfg.SMTPAddr)
		serverErrors <- server.ListenAndServe()
	}()

	stopCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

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
