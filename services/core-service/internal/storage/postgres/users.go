package postgres

import (
	"context"
	"fmt"

	"temp-mail/core-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStorage struct {
	pool *pgxpool.Pool
}

func NewUserStorage(pool *pgxpool.Pool) *UserStorage {
	return &UserStorage{pool: pool}
}

func (s *UserStorage) Create(
	ctx context.Context,
	tokenHash string,
) (*domain.User, error) {
	user := &domain.User{}

	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (token_hash)
		VALUES ($1)
		RETURNING user_id, token_hash, created_at
	`, tokenHash).Scan(
		&user.ID,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *UserStorage) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (*domain.User, error) {
	user := &domain.User{}

	err := s.pool.QueryRow(ctx, `
		SELECT user_id, token_hash, created_at
		FROM users
		WHERE token_hash = $1
	`, tokenHash).Scan(
		&user.ID,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get user by token hash: %w", err)
	}

	return user, nil
}

func (s *UserStorage) GetByID(
	ctx context.Context,
	userID uuid.UUID,
) (*domain.User, error) {
	user := &domain.User{}

	err := s.pool.QueryRow(ctx, `
		SELECT user_id, token_hash, created_at
		FROM users
		WHERE user_id = $1
	`, userID).Scan(
		&user.ID,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}
