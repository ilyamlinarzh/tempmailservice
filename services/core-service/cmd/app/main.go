package main

import (
	"fmt"
	"log/slog"
	"os"

	"temp-mail/core-service/internal/bootstrap"
	"temp-mail/core-service/internal/config"
)

func main() {
	if err := run(); err != nil {
		slog.Error("core-service failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadConfig(os.Getenv("CONFIG_PATH"))
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	return bootstrap.AppRun(*cfg)
}
