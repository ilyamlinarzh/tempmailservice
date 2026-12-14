package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"temp-mail/core-service/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, tokenHash string) (*domain.User, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.User, error)
}

type UserService struct {
	users UserRepository
}

type CreateWorkspaceResult struct {
	User  *domain.User
	Token string
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) CreateWorkspace(
	ctx context.Context,
) (*CreateWorkspaceResult, error) {
	tokenBytes := make([]byte, 32)

	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(tokenBytes)

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	user, err := s.users.Create(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	return &CreateWorkspaceResult{
		User:  user,
		Token: token,
	}, nil
}

func (s *UserService) GetByToken(
	ctx context.Context,
	token string,
) (*domain.User, error) {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	user, err := s.users.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("find user by token: %w", err)
	}

	return user, nil
}
