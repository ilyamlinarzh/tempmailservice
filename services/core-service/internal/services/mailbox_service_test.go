package services

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mailboxStorageStub struct {
	createResults []bool
	createCalls   int
	createEmail   string
	createUserID  string
	createTTL     time.Duration
	createErr     error
	extendResult  bool
	extendCalls   int
	extendEmail   string
	extendUserID  string
	extendTTL     time.Duration
	extendErr     error
}

func (s *mailboxStorageStub) CreateIfAbsent(_ context.Context, email, userID string, ttl time.Duration) (bool, error) {
	s.createCalls++
	s.createEmail, s.createUserID, s.createTTL = email, userID, ttl
	if s.createErr != nil {
		return false, s.createErr
	}
	index := s.createCalls - 1
	if index < len(s.createResults) {
		return s.createResults[index], nil
	}
	return true, nil
}

func (s *mailboxStorageStub) Extend(_ context.Context, email, userID string, ttl time.Duration) (bool, error) {
	s.extendCalls++
	s.extendEmail, s.extendUserID, s.extendTTL = email, userID, ttl
	return s.extendResult, s.extendErr
}

func TestMailboxServiceCreateAddress(t *testing.T) {
	userID := uuid.New()
	ttl := 30 * time.Minute
	storage := &mailboxStorageStub{createResults: []bool{true}}
	service := NewMailboxService(storage)

	email, err := service.CreateAddress(context.Background(), userID, " example.com ", ttl)
	if err != nil {
		t.Fatalf("CreateAddress() error = %v", err)
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		t.Fatalf("generated email %q is invalid: %v", email, err)
	}
	if !strings.HasSuffix(email, "@example.com") {
		t.Fatalf("email = %q, want @example.com domain", email)
	}
	if storage.createCalls != 1 {
		t.Fatalf("CreateIfAbsent calls = %d, want 1", storage.createCalls)
	}
	if storage.createUserID != userID.String() || storage.createTTL != ttl {
		t.Fatalf("storage args user=%q ttl=%v", storage.createUserID, storage.createTTL)
	}
}

func TestMailboxServiceCreateAddressRetriesCollision(t *testing.T) {
	storage := &mailboxStorageStub{createResults: []bool{false, false, true}}
	service := NewMailboxService(storage)

	email, err := service.CreateAddress(context.Background(), uuid.New(), "example.com", time.Hour)
	if err != nil {
		t.Fatalf("CreateAddress() error = %v", err)
	}
	if email == "" || storage.createCalls != 3 {
		t.Fatalf("email=%q calls=%d, want non-empty email after 3 attempts", email, storage.createCalls)
	}
}

func TestMailboxServiceCreateAddressStopsAfterFiveCollisions(t *testing.T) {
	storage := &mailboxStorageStub{createResults: []bool{false, false, false, false, false}}
	service := NewMailboxService(storage)

	email, err := service.CreateAddress(context.Background(), uuid.New(), "example.com", time.Hour)
	if err == nil || email != "" {
		t.Fatalf("CreateAddress() = (%q, %v), want error and empty email", email, err)
	}
	if storage.createCalls != 5 {
		t.Fatalf("CreateIfAbsent calls = %d, want 5", storage.createCalls)
	}
}

func TestMailboxServiceCreateAddressRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		userID uuid.UUID
		domain string
		ttl    time.Duration
	}{
		{name: "nil user", userID: uuid.Nil, domain: "example.com", ttl: time.Hour},
		{name: "empty domain", userID: uuid.New(), domain: "  ", ttl: time.Hour},
		{name: "invalid domain", userID: uuid.New(), domain: "not a domain", ttl: time.Hour},
		{name: "zero ttl", userID: uuid.New(), domain: "example.com", ttl: 0},
		{name: "negative ttl", userID: uuid.New(), domain: "example.com", ttl: -time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &mailboxStorageStub{}
			service := NewMailboxService(storage)
			_, err := service.CreateAddress(context.Background(), tt.userID, tt.domain, tt.ttl)
			if err == nil {
				t.Fatal("CreateAddress() error = nil, want validation error")
			}
			if storage.createCalls != 0 {
				t.Fatalf("storage calls = %d, want 0", storage.createCalls)
			}
		})
	}
}

func TestMailboxServiceCreateAddressStorageError(t *testing.T) {
	repoErr := errors.New("redis unavailable")
	storage := &mailboxStorageStub{createErr: repoErr}
	service := NewMailboxService(storage)

	_, err := service.CreateAddress(context.Background(), uuid.New(), "example.com", time.Hour)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want %v", err, repoErr)
	}
}

func TestMailboxServiceExtendAddress(t *testing.T) {
	userID := uuid.New()
	ttl := time.Hour
	storage := &mailboxStorageStub{extendResult: true}
	service := NewMailboxService(storage)

	err := service.ExtendAddress(context.Background(), userID, "  TEST@example.com ", ttl)
	if err != nil {
		t.Fatalf("ExtendAddress() error = %v", err)
	}
	if storage.extendCalls != 1 || storage.extendEmail != "test@example.com" {
		t.Fatalf("extend calls=%d email=%q", storage.extendCalls, storage.extendEmail)
	}
	if storage.extendUserID != userID.String() || storage.extendTTL != ttl {
		t.Fatalf("storage args user=%q ttl=%v", storage.extendUserID, storage.extendTTL)
	}
}

func TestMailboxServiceExtendAddressRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		userID uuid.UUID
		email  string
		ttl    time.Duration
	}{
		{name: "nil user", userID: uuid.Nil, email: "a@example.com", ttl: time.Hour},
		{name: "empty email", userID: uuid.New(), email: " ", ttl: time.Hour},
		{name: "invalid email", userID: uuid.New(), email: "invalid", ttl: time.Hour},
		{name: "zero ttl", userID: uuid.New(), email: "a@example.com", ttl: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := &mailboxStorageStub{extendResult: true}
			err := NewMailboxService(storage).ExtendAddress(context.Background(), tt.userID, tt.email, tt.ttl)
			if err == nil {
				t.Fatal("ExtendAddress() error = nil, want validation error")
			}
			if storage.extendCalls != 0 {
				t.Fatalf("storage calls = %d, want 0", storage.extendCalls)
			}
		})
	}
}

func TestMailboxServiceExtendAddressNotFound(t *testing.T) {
	storage := &mailboxStorageStub{extendResult: false}
	err := NewMailboxService(storage).ExtendAddress(context.Background(), uuid.New(), "a@example.com", time.Hour)
	if !errors.Is(err, ErrMailboxNotFound) {
		t.Fatalf("error = %v, want ErrMailboxNotFound", err)
	}
}

func TestMailboxServiceExtendAddressStorageError(t *testing.T) {
	repoErr := errors.New("redis unavailable")
	storage := &mailboxStorageStub{extendErr: repoErr}
	err := NewMailboxService(storage).ExtendAddress(context.Background(), uuid.New(), "a@example.com", time.Hour)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}
