package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr    string
	GRPCAddr    string
	SwaggerPath string
	GRPCTarget  string

	PostgresDSN string

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	KafkaBrokers []string
	KafkaTopic   string
	KafkaGroupID string

	MailDomain string
	MailboxTTL time.Duration
}

func Load() (Config, error) {
	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	postgresPassword := os.Getenv("POSTGRES_PASSWORD")
	if postgresPassword == "" {
		return Config{}, fmt.Errorf("POSTGRES_PASSWORD is required")
	}

	postgresUser := getEnv("POSTGRES_USER", "postgres")
	postgresDB := getEnv("POSTGRES_DB", "temp_mail")
	postgresHost := getEnv("POSTGRES_HOST", "postgres")
	postgresPort := getEnv("POSTGRES_PORT", "5432")

	postgresURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(postgresUser, postgresPassword),
		Host:   net.JoinHostPort(postgresHost, postgresPort),
		Path:   postgresDB,
	}

	query := url.Values{}
	query.Set("sslmode", getEnv("POSTGRES_SSLMODE", "disable"))
	postgresURL.RawQuery = query.Encode()

	kafkaBrokers := strings.Split(getEnv("KAFKA_BROKERS", "kafka:9092"), ",")

	for i := range kafkaBrokers {
		kafkaBrokers[i] = strings.TrimSpace(kafkaBrokers[i])
	}

	mailboxTTL, err := time.ParseDuration(
		getEnv("MAILBOX_TTL", ""),
	)
	if err != nil || mailboxTTL <= 0 {
		return Config{}, fmt.Errorf("invalid MAILBOX_TTL")
	}

	mailDomain := strings.TrimSpace(os.Getenv("MAIL_DOMAIN"))
	if mailDomain == "" {
		return Config{}, fmt.Errorf("MAIL_DOMAIN is required")
	}

	return Config{
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		GRPCAddr:    getEnv("GRPC_ADDR", ":50051"),
		SwaggerPath: getEnv("SWAGGER_PATH", "../../docs/public.swagger.json"),
		GRPCTarget:  getEnv("GRPC_TARGET", "127.0.0.1:50051"),

		PostgresDSN: postgresURL.String(),

		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       redisDB,

		KafkaBrokers: kafkaBrokers,
		KafkaTopic:   getEnv("KAFKA_TOPIC", "incoming.emails"),
		KafkaGroupID: getEnv("KAFKA_GROUP_ID", "core-service"),

		MailDomain: mailDomain,
		MailboxTTL: mailboxTTL,
	}, nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
