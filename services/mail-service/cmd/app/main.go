package main

import (
	"log/slog"
	"os"

	"temp-mail/mail-service/internal/bootstrap"
)

func main() {
	if err := bootstrap.AppRun(); err != nil {
		slog.Error("mail-service failed", "error", err)
		os.Exit(1)
	}
}
