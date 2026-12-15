package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"temp-mail/core-service/internal/domain"
	"temp-mail/core-service/internal/services"

	"github.com/google/uuid"
)

type handlerUserRepoStub struct {
	user *domain.User
	err  error
}

func (r *handlerUserRepoStub) Create(context.Context, string) (*domain.User, error) {
	return r.user, r.err
}
func (r *handlerUserRepoStub) GetByTokenHash(context.Context, string) (*domain.User, error) {
	return r.user, r.err
}

type handlerLetterRepoStub struct {
	letters []domain.Letter
	letter  *domain.Letter
	listErr error
	getErr  error
	delN    int64
	delErr  error
	limit   int
	offset  int
	userID  uuid.UUID
}

func (r *handlerLetterRepoStub) Create(context.Context, *domain.Letter) error { return nil }
func (r *handlerLetterRepoStub) GetByID(_ context.Context, userID, _ uuid.UUID) (*domain.Letter, error) {
	r.userID = userID
	return r.letter, r.getErr
}
func (r *handlerLetterRepoStub) ListByUserID(_ context.Context, userID uuid.UUID, limit, offset int) ([]domain.Letter, error) {
	r.userID, r.limit, r.offset = userID, limit, offset
	return r.letters, r.listErr
}
func (r *handlerLetterRepoStub) DeleteByUserID(_ context.Context, userID uuid.UUID) (int64, error) {
	r.userID = userID
	return r.delN, r.delErr
}

type handlerMailboxStorageStub struct{}

func (handlerMailboxStorageStub) CreateIfAbsent(context.Context, string, string, time.Duration) (bool, error) {
	return true, nil
}
func (handlerMailboxStorageStub) Extend(context.Context, string, string, time.Duration) (bool, error) {
	return true, nil
}

func newTestHandler(letterRepo *handlerLetterRepoStub) *Handler {
	userService := services.NewUserService(&handlerUserRepoStub{user: &domain.User{ID: uuid.New()}})
	return NewHandler(
		userService,
		services.NewLetterService(letterRepo),
		services.NewMailboxService(handlerMailboxStorageStub{}),
		"example.com",
		time.Hour,
	)
}

func requestWithUser(method, target string, user *domain.User) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	ctx := context.WithValue(req.Context(), userContextKey, user)
	return req.WithContext(ctx)
}

func TestListLettersRequiresUser(t *testing.T) {
	handler := newTestHandler(&handlerLetterRepoStub{})
	rec := httptest.NewRecorder()
	handler.ListLetters(rec, httptest.NewRequest(http.MethodGet, "/api/v1/letters", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestListLettersValidatesPagination(t *testing.T) {
	for _, query := range []string{"?limit=0", "?limit=51", "?limit=abc", "?offset=-1", "?offset=abc"} {
		t.Run(query, func(t *testing.T) {
			repo := &handlerLetterRepoStub{}
			handler := newTestHandler(repo)
			req := requestWithUser(http.MethodGet, "/api/v1/letters"+query, &domain.User{ID: uuid.New()})
			rec := httptest.NewRecorder()
			handler.ListLetters(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
			if repo.limit != 0 || repo.offset != 0 {
				t.Fatal("repository must not be called for invalid pagination")
			}
		})
	}
}

func TestListLettersPassesPaginationAndReturnsJSON(t *testing.T) {
	user := &domain.User{ID: uuid.New()}
	repo := &handlerLetterRepoStub{letters: []domain.Letter{{ID: uuid.New(), UserID: user.ID}}}
	handler := newTestHandler(repo)
	req := requestWithUser(http.MethodGet, "/api/v1/letters?limit=10&offset=5", user)
	rec := httptest.NewRecorder()

	handler.ListLetters(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%q", rec.Code, rec.Body.String())
	}
	if repo.userID != user.ID || repo.limit != 10 || repo.offset != 5 {
		t.Fatalf("repository args user=%s limit=%d offset=%d", repo.userID, repo.limit, repo.offset)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}

func TestListLettersRepositoryError(t *testing.T) {
	repo := &handlerLetterRepoStub{listErr: errors.New("database down")}
	handler := newTestHandler(repo)
	req := requestWithUser(http.MethodGet, "/api/v1/letters", &domain.User{ID: uuid.New()})
	rec := httptest.NewRecorder()

	handler.ListLetters(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestGetLetterResponses(t *testing.T) {
	letterID := uuid.New()
	user := &domain.User{ID: uuid.New()}
	tests := []struct {
		name       string
		pathID     string
		letter     *domain.Letter
		wantStatus int
	}{
		{name: "found", pathID: letterID.String(), letter: &domain.Letter{ID: letterID}, wantStatus: http.StatusOK},
		{name: "not found", pathID: letterID.String(), wantStatus: http.StatusNotFound},
		{name: "invalid id", pathID: "bad-id", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &handlerLetterRepoStub{letter: tt.letter}
			handler := newTestHandler(repo)
			req := requestWithUser(http.MethodGet, "/api/v1/letters/"+tt.pathID, user)
			req.SetPathValue("id", tt.pathID)
			rec := httptest.NewRecorder()
			handler.GetLetter(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusBadRequest && repo.userID != user.ID {
				t.Fatalf("repository user = %s, want %s", repo.userID, user.ID)
			}
		})
	}
}

func TestDeleteLetters(t *testing.T) {
	user := &domain.User{ID: uuid.New()}
	repo := &handlerLetterRepoStub{delN: 4}
	handler := newTestHandler(repo)
	rec := httptest.NewRecorder()
	handler.DeleteLetters(rec, requestWithUser(http.MethodDelete, "/api/v1/letters", user))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%q", rec.Code, rec.Body.String())
	}
	if repo.userID != user.ID {
		t.Fatalf("deleted user = %s, want %s", repo.userID, user.ID)
	}
}

func TestExtendMailboxMapsNotFound(t *testing.T) {
	// This handler is exercised through the real service; a storage returning
	// false models an expired mailbox or an address owned by another user.
	storage := &handlerMailboxStorageStub{}
	handler := newTestHandler(&handlerLetterRepoStub{})
	handler.mailboxes = services.NewMailboxService(extendNotFoundStorage{})
	req := requestWithUser(http.MethodPost, "/api/v1/mailboxes/a@example.com/extend", &domain.User{ID: uuid.New()})
	req.SetPathValue("email", "a@example.com")
	rec := httptest.NewRecorder()

	handler.ExtendMailbox(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	_ = storage
}

type extendNotFoundStorage struct{}

func (extendNotFoundStorage) CreateIfAbsent(context.Context, string, string, time.Duration) (bool, error) {
	return true, nil
}
func (extendNotFoundStorage) Extend(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
