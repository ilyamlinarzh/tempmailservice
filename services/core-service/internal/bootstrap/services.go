package bootstrap

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	redisclient "github.com/redis/go-redis/v9"

	"temp-mail/core-service/internal/config"
	grpcserver "temp-mail/core-service/internal/grpc"
	"temp-mail/core-service/internal/kafka"
	"temp-mail/core-service/internal/services"
	"temp-mail/core-service/internal/storage/postgres"
	redisstorage "temp-mail/core-service/internal/storage/redis"
)

func InitUserService(pool *pgxpool.Pool) *services.UserService {
	return services.NewUserService(postgres.NewUserStorage(pool))
}

func InitLetterService(pool *pgxpool.Pool) *services.LetterService {
	return services.NewLetterService(postgres.NewLetterStorage(pool))
}

func InitMailboxService(client *redisclient.Client) (*services.MailboxService, *redisstorage.MailboxStorage) {
	storage := redisstorage.NewMailboxStorage(client)
	return services.NewMailboxService(storage), storage
}

func InitMailboxAPI(users *services.UserService, letters *services.LetterService, mailboxes *services.MailboxService, storage *redisstorage.MailboxStorage, mailDomain string, mailboxTTL time.Duration) *grpcserver.MailboxServer {
	return grpcserver.NewMailboxServer(users, letters, mailboxes, storage, mailDomain, mailboxTTL)
}

func InitKafkaConsumer(cfg config.Config, letters *services.LetterService) *kafka.Consumer {
	return kafka.NewConsumer(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID, letters)
}
