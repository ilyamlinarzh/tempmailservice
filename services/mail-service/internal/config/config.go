package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	SMTPAddr       string
	GRPCAddr       string
	KafkaBrokers   []string
	KafkaTopic     string
	CoreGRPCAddr   string
	MailDomain     string
	SMTPMaxMessage int
}

func Load() (*Config, error) {
	cfg := &Config{
		SMTPAddr:       getEnv("SMTP_ADDR", ":2525"),
		GRPCAddr:       getEnv("MAIL_GRPC_ADDR", ":50052"),
		KafkaTopic:     getEnv("KAFKA_TOPIC", "incoming.emails"),
		CoreGRPCAddr:   getEnv("CORE_GRPC_ADDR", "core-service:50051"),
		MailDomain:     strings.TrimSpace(os.Getenv("MAIL_DOMAIN")),
		SMTPMaxMessage: 10 * 1024 * 1024,
	}

	brokers := getEnv("KAFKA_BROKERS", "kafka:9092")
	for _, broker := range strings.Split(brokers, ",") {
		broker = strings.TrimSpace(broker)
		if broker != "" {
			cfg.KafkaBrokers = append(cfg.KafkaBrokers, broker)
		}
	}

	if cfg.MailDomain == "" {
		return nil, fmt.Errorf("MAIL_DOMAIN is required")
	}

	if len(cfg.KafkaBrokers) == 0 {
		return nil, fmt.Errorf("KAFKA_BROKERS must contain at least one broker")
	}

	if cfg.SMTPMaxMessage <= 0 {
		return nil, fmt.Errorf("SMTP_MAX_MESSAGE must be positive")
	}

	_ = strconv.IntSize
	_ = time.Second

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
