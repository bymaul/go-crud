package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bymaul/go-crud/internal/middleware"
)

func TestRequireRole(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("allows matching role", func(t *testing.T) {
		handler := middleware.RequireRole(middleware.RoleAdmin)(next)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, middleware.RoleAdmin)
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("allows admin always", func(t *testing.T) {
		handler := middleware.RequireRole(middleware.RoleUser)(next)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, middleware.RoleAdmin)
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("rejects non-matching role", func(t *testing.T) {
		handler := middleware.RequireRole(middleware.RoleAdmin)(next)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, middleware.RoleUser)
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("rejects missing role", func(t *testing.T) {
		handler := middleware.RequireRole(middleware.RoleAdmin)(next)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("allows any of multiple roles", func(t *testing.T) {
		handler := middleware.RequireRole(middleware.RoleAdmin, middleware.RoleEditor)(next)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, middleware.RoleEditor)
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestGetUserID(t *testing.T) {
	t.Run("returns user id from context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, "user-123")
		req = req.WithContext(ctx)

		assert.Equal(t, "user-123", middleware.GetUserID(req))
	})

	t.Run("returns empty string when not set", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)

		assert.Equal(t, "", middleware.GetUserID(req))
	})
}

func TestGetRole(t *testing.T) {
	t.Run("returns role from context", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		ctx := context.WithValue(req.Context(), middleware.RoleKey, middleware.RoleAdmin)
		req = req.WithContext(ctx)

		assert.Equal(t, middleware.RoleAdmin, middleware.GetRole(req))
	})

	t.Run("returns empty string when not set", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)

		assert.Equal(t, "", middleware.GetRole(req))
	})
}
