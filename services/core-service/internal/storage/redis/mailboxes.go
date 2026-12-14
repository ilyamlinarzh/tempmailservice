package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type MailboxStorage struct {
	client *redis.Client
}

func NewMailboxStorage(client *redis.Client) *MailboxStorage {
	return &MailboxStorage{
		client: client,
	}
}

func (s *MailboxStorage) Save(
	ctx context.Context,
	email string,
	userID string,
	ttl time.Duration,
) error {
	key := fmt.Sprintf("mailbox:active:%s", email)

	return s.client.Set(ctx, key, userID, ttl).Err()
}

func (s *MailboxStorage) GetUserID(
	ctx context.Context,
	email string,
) (string, error) {
	key := fmt.Sprintf("mailbox:active:%s", email)

	userID, err := s.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}

		return "", fmt.Errorf("get mailbox owner: %w", err)
	}

	return userID, nil
}

func (s *MailboxStorage) Delete(
	ctx context.Context,
	email string,
) error {
	key := fmt.Sprintf("mailbox:active:%s", email)

	return s.client.Del(ctx, key).Err()
}

func (s *MailboxStorage) CreateIfAbsent(
	ctx context.Context,
	email string,
	userID string,
	ttl time.Duration,
) (bool, error) {
	key := fmt.Sprintf("mailbox:active:%s", email)

	created, err := s.client.SetNX(ctx, key, userID, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("create mailbox: %w", err)
	}

	return created, nil
}
