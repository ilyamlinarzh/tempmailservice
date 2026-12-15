package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"temp-mail/core-service/internal/domain"

	"github.com/google/uuid"
)

type userRepositoryStub struct {
	createdHash string
	foundHash   string
	user        *domain.User
	createErr   error
	getErr      error
}

func (r *userRepositoryStub) Create(_ context.Context, hash string) (*domain.User, error) {
	r.createdHash = hash
	if r.createErr != nil {
		return nil, r.createErr
	}
	return r.user, nil
}

func (r *userRepositoryStub) GetByTokenHash(_ context.Context, hash string) (*domain.User, error) {
	r.foundHash = hash
	if r.getErr != nil {
		return nil, r.getErr
	}
	return r.user, nil
}

func TestUserServiceCreateWorkspace(t *testing.T) {
	user := &domain.User{ID: uuid.New(), CreatedAt: time.Now()}
	repo := &userRepositoryStub{user: user}
	service := NewUserService(repo)

	result, err := service.CreateWorkspace(context.Background())
	if err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	if result == nil || result.User != user {
		t.Fatalf("CreateWorkspace() result = %#v, want user %p", result, user)
	}
	if len(result.Token) != 43 {
		t.Fatalf("token length = %d, want 43", len(result.Token))
	}
	if strings.ContainsAny(result.Token, "+/=") {
		t.Fatalf("token %q is not raw URL-safe base64", result.Token)
	}
	sum := sha256.Sum256([]byte(result.Token))
	wantHash := hex.EncodeToString(sum[:])
	if repo.createdHash != wantHash {
		t.Fatalf("stored hash = %q, want %q", repo.createdHash, wantHash)
	}
	if repo.createdHash == result.Token {
		t.Fatal("repository must receive token hash, not plaintext token")
	}
}

func TestUserServiceCreateWorkspaceRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	service := NewUserService(&userRepositoryStub{createErr: repoErr})

	result, err := service.CreateWorkspace(context.Background())
	if result != nil {
		t.Fatalf("result = %#v, want nil", result)
	}
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}

func TestUserServiceGetByToken(t *testing.T) {
	user := &domain.User{ID: uuid.New()}
	repo := &userRepositoryStub{user: user}
	service := NewUserService(repo)
	token := "example-workspace-token"

	got, err := service.GetByToken(context.Background(), token)
	if err != nil {
		t.Fatalf("GetByToken() error = %v", err)
	}
	if got != user {
		t.Fatalf("GetByToken() = %p, want %p", got, user)
	}
	sum := sha256.Sum256([]byte(token))
	wantHash := hex.EncodeToString(sum[:])
	if repo.foundHash != wantHash {
		t.Fatalf("lookup hash = %q, want %q", repo.foundHash, wantHash)
	}
}

func TestUserServiceGetByTokenRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	service := NewUserService(&userRepositoryStub{getErr: repoErr})

	_, err := service.GetByToken(context.Background(), "token")
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}
