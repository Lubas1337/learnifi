package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"lubax.net/internal/application/ports"
	"lubax.net/pkg/httputil"
)

const (
	userIDKey contextKey = "user_id"
	userRole  contextKey = "user_role"
)

// Auth валидирует JWT из заголовка Authorization: Bearer <token>.
// При успехе добавляет user_id и role в context.
func Auth(tokenService ports.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r)
			if token == "" {
				httputil.Error(w, http.StatusUnauthorized, "missing authorization token")
				return
			}

			claims, err := tokenService.ValidateAccessToken(token)
			if err != nil {
				httputil.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, userRole, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithUserID добавляет user_id в context.
func WithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey, id)
}

// UserIDFromContext извлекает user_id из context.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

// RoleFromContext извлекает роль из context.
func RoleFromContext(ctx context.Context) string {
	role, _ := ctx.Value(userRole).(string)
	return role
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(auth, "Bearer ")
}
