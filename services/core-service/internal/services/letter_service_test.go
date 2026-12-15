package services

import (
	"context"
	"errors"
	"testing"

	"temp-mail/core-service/internal/domain"

	"github.com/google/uuid"
)

type letterRepositoryStub struct {
	created      *domain.Letter
	createErr    error
	found        *domain.Letter
	getErr       error
	listed       []domain.Letter
	listErr      error
	listUserID   uuid.UUID
	listLimit    int
	listOffset   int
	deleted      int64
	deleteUserID uuid.UUID
	deleteErr    error
}

func (r *letterRepositoryStub) Create(_ context.Context, letter *domain.Letter) error {
	r.created = letter
	return r.createErr
}
func (r *letterRepositoryStub) GetByID(_ context.Context, userID, letterID uuid.UUID) (*domain.Letter, error) {
	r.listUserID = userID
	return r.found, r.getErr
}
func (r *letterRepositoryStub) ListByUserID(_ context.Context, userID uuid.UUID, limit, offset int) ([]domain.Letter, error) {
	r.listUserID, r.listLimit, r.listOffset = userID, limit, offset
	return r.listed, r.listErr
}
func (r *letterRepositoryStub) DeleteByUserID(_ context.Context, userID uuid.UUID) (int64, error) {
	r.deleteUserID = userID
	return r.deleted, r.deleteErr
}

func TestLetterServiceCreate(t *testing.T) {
	letter := &domain.Letter{UserID: uuid.New(), Email: "inbox@example.com"}
	repo := &letterRepositoryStub{}
	if err := NewLetterService(repo).Create(context.Background(), letter); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repo.created != letter {
		t.Fatal("repository did not receive the letter")
	}
}

func TestLetterServiceCreateRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name   string
		letter *domain.Letter
	}{
		{name: "missing user", letter: &domain.Letter{Email: "a@example.com"}},
		{name: "missing email", letter: &domain.Letter{UserID: uuid.New()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &letterRepositoryStub{}
			err := NewLetterService(repo).Create(context.Background(), tt.letter)
			if err == nil {
				t.Fatal("Create() error = nil, want validation error")
			}
			if repo.created != nil {
				t.Fatal("repository must not be called for invalid input")
			}
		})
	}
}

func TestLetterServiceCreateRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	letter := &domain.Letter{UserID: uuid.New(), Email: "a@example.com"}
	err := NewLetterService(&letterRepositoryStub{createErr: repoErr}).Create(context.Background(), letter)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}

func TestLetterServiceGetByID(t *testing.T) {
	userID, letterID := uuid.New(), uuid.New()
	letter := &domain.Letter{ID: letterID, UserID: userID}
	repo := &letterRepositoryStub{found: letter}

	got, err := NewLetterService(repo).GetByID(context.Background(), userID, letterID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got != letter || repo.listUserID != userID {
		t.Fatalf("GetByID() = %#v, repository user = %s", got, repo.listUserID)
	}
}

func TestLetterServiceGetByIDRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	_, err := NewLetterService(&letterRepositoryStub{getErr: repoErr}).GetByID(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}

func TestLetterServiceListByUserIDNormalizesPagination(t *testing.T) {
	tests := []struct {
		name       string
		limit      int
		offset     int
		wantLimit  int
		wantOffset int
	}{
		{name: "defaults", limit: 0, offset: -1, wantLimit: 20, wantOffset: 0},
		{name: "caps maximum limit", limit: 150, offset: 4, wantLimit: 100, wantOffset: 4},
		{name: "keeps valid values", limit: 25, offset: 10, wantLimit: 25, wantOffset: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID := uuid.New()
			repo := &letterRepositoryStub{listed: []domain.Letter{{ID: uuid.New()}}}
			got, err := NewLetterService(repo).ListByUserID(context.Background(), userID, tt.limit, tt.offset)
			if err != nil {
				t.Fatalf("ListByUserID() error = %v", err)
			}
			if len(got) != 1 || repo.listUserID != userID {
				t.Fatalf("unexpected result or user: %#v, %s", got, repo.listUserID)
			}
			if repo.listLimit != tt.wantLimit || repo.listOffset != tt.wantOffset {
				t.Fatalf("pagination = (%d, %d), want (%d, %d)", repo.listLimit, repo.listOffset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestLetterServiceListByUserIDRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	_, err := NewLetterService(&letterRepositoryStub{listErr: repoErr}).ListByUserID(context.Background(), uuid.New(), 10, 0)
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}

func TestLetterServiceDeleteByUserID(t *testing.T) {
	userID := uuid.New()
	repo := &letterRepositoryStub{deleted: 3}
	count, err := NewLetterService(repo).DeleteByUserID(context.Background(), userID)
	if err != nil {
		t.Fatalf("DeleteByUserID() error = %v", err)
	}
	if count != 3 || repo.deleteUserID != userID {
		t.Fatalf("count=%d user=%s", count, repo.deleteUserID)
	}
}

func TestLetterServiceDeleteByUserIDRejectsNilUser(t *testing.T) {
	repo := &letterRepositoryStub{}
	count, err := NewLetterService(repo).DeleteByUserID(context.Background(), uuid.Nil)
	if err == nil || count != 0 {
		t.Fatalf("DeleteByUserID() = (%d, %v), want (0, error)", count, err)
	}
	if repo.deleteUserID != uuid.Nil {
		t.Fatal("repository must not be called for nil user")
	}
}

func TestLetterServiceDeleteByUserIDRepositoryError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	_, err := NewLetterService(&letterRepositoryStub{deleteErr: repoErr}).DeleteByUserID(context.Background(), uuid.New())
	if !errors.Is(err, repoErr) {
		t.Fatalf("error = %v, want wrapped %v", err, repoErr)
	}
}
