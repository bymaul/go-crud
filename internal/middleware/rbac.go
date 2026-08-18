package middleware

import (
	"net/http"

	"github.com/bymaul/go-crud/internal/response"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(RoleKey).(string)
			if !ok || role == "" {
				response.Error(w, http.StatusUnauthorized, "missing user role")
				return
			}

			if role == "admin" || allowed[role] {
				next.ServeHTTP(w, r)
				return
			}

			response.Error(w, http.StatusForbidden, "insufficient permissions")
		})
	}
}
