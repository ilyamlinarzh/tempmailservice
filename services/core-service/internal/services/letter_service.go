package services

import (
	"context"
	"fmt"

	"temp-mail/core-service/internal/domain"

	"github.com/google/uuid"
)

type LetterRepository interface {
	Create(ctx context.Context, letter *domain.Letter) error
	GetByID(ctx context.Context, userID uuid.UUID, letterID uuid.UUID) (*domain.Letter, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, limit int, offset int) ([]domain.Letter, error)
	DeleteByUserID(ctx context.Context, userID uuid.UUID) (int64, error)
}

type LetterService struct {
	letters LetterRepository
}

func NewLetterService(letters LetterRepository) *LetterService {
	return &LetterService{
		letters: letters,
	}
}

func (s *LetterService) Create(
	ctx context.Context,
	letter *domain.Letter,
) error {
	if letter.UserID == uuid.Nil {
		return fmt.Errorf("user ID is required")
	}

	if letter.Email == "" {
		return fmt.Errorf("email is required")
	}

	if err := s.letters.Create(ctx, letter); err != nil {
		return fmt.Errorf("save letter: %w", err)
	}

	return nil
}

func (s *LetterService) GetByID(
	ctx context.Context,
	userID uuid.UUID,
	letterID uuid.UUID,
) (*domain.Letter, error) {
	letter, err := s.letters.GetByID(ctx, userID, letterID)
	if err != nil {
		return nil, fmt.Errorf("get letter: %w", err)
	}

	return letter, nil
}

func (s *LetterService) ListByUserID(
	ctx context.Context,
	userID uuid.UUID,
	limit int,
	offset int,
) ([]domain.Letter, error) {
	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		offset = 0
	}

	letters, err := s.letters.ListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list letters: %w", err)
	}

	return letters, nil
}

func (s *LetterService) DeleteByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (int64, error) {
	if userID == uuid.Nil {
		return 0, fmt.Errorf("user ID is required")
	}

	deletedCount, err := s.letters.DeleteByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("delete letters: %w", err)
	}

	return deletedCount, nil
}
