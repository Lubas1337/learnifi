package middleware

import (
	"net/http"

	"lubax.net/internal/application/ports"
	"lubax.net/pkg/httputil"
)

// RequirePermission проверяет RBAC permission через casbin.
// Применяется после Auth middleware (role уже в context).
func RequirePermission(authorizer ports.Authorizer, resource, action string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleFromContext(r.Context())
			if role == "" {
				httputil.Error(w, http.StatusForbidden, "forbidden")
				return
			}

			allowed, err := authorizer.Enforce(role, resource, action)
			if err != nil || !allowed {
				httputil.Error(w, http.StatusForbidden, "forbidden")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
