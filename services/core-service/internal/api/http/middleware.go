package http

import (
	"context"
	"net/http"
	"strings"

	"temp-mail/core-service/internal/domain"
	"temp-mail/core-service/internal/services"
)

type contextKey string

const userContextKey contextKey = "user"

func AuthMiddleware(
	userService *services.UserService,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")

			token := strings.TrimSpace(
				strings.TrimPrefix(authHeader, "Bearer "),
			)

			if token == "" || token == authHeader {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			user, err := userService.GetByToken(r.Context(), token)
			if err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			if user == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				userContextKey,
				user,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserFromContext(ctx context.Context) (*domain.User, bool) {
	user, ok := ctx.Value(userContextKey).(*domain.User)
	return user, ok
}
