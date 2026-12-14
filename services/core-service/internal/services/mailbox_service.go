package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

type MailboxStorage interface {
	CreateIfAbsent(
		ctx context.Context,
		email string,
		userID string,
		ttl time.Duration,
	) (bool, error)
}

type MailboxService struct {
	storage MailboxStorage
}

func NewMailboxService(storage MailboxStorage) *MailboxService {
	return &MailboxService{storage: storage}
}

func (s *MailboxService) CreateAddress(
	ctx context.Context,
	userID uuid.UUID,
	domain string,
	ttl time.Duration,
) (string, error) {
	domain = strings.TrimSpace(strings.TrimPrefix(domain, "@"))

	if userID == uuid.Nil {
		return "", fmt.Errorf("invalid user ID")
	}

	if domain == "" {
		return "", fmt.Errorf("domain is required")
	}

	if ttl <= 0 {
		return "", fmt.Errorf("TTL must be positive")
	}

	for range 5 {
		randomBytes := make([]byte, 12)

		if _, err := rand.Read(randomBytes); err != nil {
			return "", fmt.Errorf("generate email address: %w", err)
		}

		localPart := hex.EncodeToString(randomBytes)
		email := localPart + "@" + domain

		if _, err := mail.ParseAddress(email); err != nil {
			return "", fmt.Errorf("invalid email address: %w", err)
		}

		created, err := s.storage.CreateIfAbsent(
			ctx,
			email,
			userID.String(),
			ttl,
		)
		if err != nil {
			return "", err
		}

		if created {
			return email, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique email address")
}
