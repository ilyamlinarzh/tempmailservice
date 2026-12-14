package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"temp-mail/core-service/internal/domain"
)

type LetterStorage struct {
	pool *pgxpool.Pool
}

func NewLetterStorage(pool *pgxpool.Pool) *LetterStorage {
	return &LetterStorage{pool: pool}
}

func (s *LetterStorage) Create(
	ctx context.Context,
	letter *domain.Letter,
) error {
	query := `
		INSERT INTO letters (
			message_id,
			user_id,
			email,
			sender,
			title,
			letter,
			files
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (message_id) DO NOTHING
		RETURNING letter_id, created_at
	`

	err := s.pool.QueryRow(
		ctx,
		query,
		letter.MessageID,
		letter.UserID,
		letter.Email,
		letter.From,
		letter.Title,
		letter.Body,
		letter.Files,
	).Scan(
		&letter.ID,
		&letter.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}

		return fmt.Errorf("create letter: %w", err)
	}

	return nil
}

func (s *LetterStorage) GetByID(
	ctx context.Context,
	userID uuid.UUID,
	letterID uuid.UUID,
) (*domain.Letter, error) {
	letter := &domain.Letter{}

	err := s.pool.QueryRow(ctx, `
		SELECT letter_id, user_id, email, sender, title, letter, files, created_at
		FROM letters
		WHERE letter_id = $1 AND user_id = $2
	`, letterID, userID).Scan(
		&letter.ID,
		&letter.UserID,
		&letter.Email,
		&letter.From,
		&letter.Title,
		&letter.Body,
		&letter.Files,
		&letter.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("get letter: %w", err)
	}

	return letter, nil
}

func (s *LetterStorage) ListByUserID(
	ctx context.Context,
	userID uuid.UUID,
	limit int,
	offset int,
) ([]domain.Letter, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT letter_id, user_id, email, sender, title, letter, files, created_at
		FROM letters
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list letters: %w", err)
	}
	defer rows.Close()

	letters := make([]domain.Letter, 0)

	for rows.Next() {
		var letter domain.Letter

		err := rows.Scan(
			&letter.ID,
			&letter.UserID,
			&letter.Email,
			&letter.From,
			&letter.Title,
			&letter.Body,
			&letter.Files,
			&letter.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan letter: %w", err)
		}

		letters = append(letters, letter)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate letters: %w", err)
	}

	return letters, nil
}

func (s *LetterStorage) DeleteByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (int64, error) {
	result, err := s.pool.Exec(ctx, `
		DELETE FROM letters
		WHERE user_id = $1
	`, userID)
	if err != nil {
		return 0, fmt.Errorf("delete user letters: %w", err)
	}

	return result.RowsAffected(), nil
}
