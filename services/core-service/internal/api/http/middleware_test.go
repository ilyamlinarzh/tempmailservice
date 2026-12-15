package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"temp-mail/core-service/internal/domain"
	"temp-mail/core-service/internal/services"

	"github.com/google/uuid"
)

type middlewareUserRepoStub struct {
	user *domain.User
	err  error
}

func (r *middlewareUserRepoStub) Create(context.Context, string) (*domain.User, error) {
	return nil, errors.New("unexpected Create call")
}
func (r *middlewareUserRepoStub) GetByTokenHash(context.Context, string) (*domain.User, error) {
	return r.user, r.err
}

func TestAuthMiddleware(t *testing.T) {
	user := &domain.User{ID: uuid.New()}
	tests := []struct {
		name       string
		header     string
		repoUser   *domain.User
		repoErr    error
		wantStatus int
		wantNext   bool
	}{
		{name: "valid bearer token", header: "Bearer valid-token", repoUser: user, wantStatus: http.StatusOK, wantNext: true},
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{name: "token without bearer scheme", header: "valid-token", wantStatus: http.StatusUnauthorized},
		{name: "unknown token", header: "Bearer unknown", wantStatus: http.StatusUnauthorized},
		{name: "repository failure", header: "Bearer token", repoErr: errors.New("database down"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := services.NewUserService(&middlewareUserRepoStub{user: tt.repoUser, err: tt.repoErr})
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				gotUser, ok := UserFromContext(r.Context())
				if !ok || gotUser != user {
					t.Errorf("user in context = (%#v, %v), want (%p, true)", gotUser, ok, user)
				}
				w.WriteHeader(http.StatusOK)
			})
			handler := AuthMiddleware(service)(next)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if nextCalled != tt.wantNext {
				t.Fatalf("next called = %v, want %v", nextCalled, tt.wantNext)
			}
		})
	}
}

func TestUserFromContextWithoutUser(t *testing.T) {
	user, ok := UserFromContext(context.Background())
	if ok || user != nil {
		t.Fatalf("UserFromContext() = (%#v, %v), want (nil, false)", user, ok)
	}
}
