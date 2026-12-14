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

func (s *MailboxStorage) Extend(
	ctx context.Context,
	email string,
	userID string,
	ttl time.Duration,
) (bool, error) {
	key := fmt.Sprintf("mailbox:active:%s", email)

	script := redis.NewScript(`
		local current_user_id = redis.call("GET", KEYS[1])

		if not current_user_id then
			return 0
		end

		if current_user_id ~= ARGV[1] then
			return 0
		end

		redis.call("EXPIRE", KEYS[1], ARGV[2])

		return 1
	`)

	extended, err := script.Run(
		ctx,
		s.client,
		[]string{key},
		userID,
		int64(ttl.Seconds()),
	).Int()

	if err != nil {
		return false, fmt.Errorf("extend mailbox: %w", err)
	}

	return extended == 1, nil
}
