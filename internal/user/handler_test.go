package user_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bymaul/go-crud/internal/middleware"
	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/user"
)

type mockService struct {
	mock.Mock
}

func (m *mockService) Create(ctx context.Context, req user.CreateUserRequest) (*user.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockService) GetByID(ctx context.Context, id string) (*user.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockService) List(ctx context.Context, params pagination.Params) ([]user.User, int, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]user.User), args.Int(1), args.Error(2)
}

func (m *mockService) Update(ctx context.Context, id string, req user.UpdateUserRequest) (*user.User, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestHandler_Create(t *testing.T) {
	svc := new(mockService)
	h := user.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		reqBody := `{"name":"Alice","email":"alice@example.com","password":"secret123"}`
		expected := &user.User{
			ID: "test-uuid", Name: "Alice", Email: "alice@example.com",
			CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}

		svc.On("Create", mock.Anything, user.CreateUserRequest{
			Name: "Alice", Email: "alice@example.com", Password: "secret123",
		}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

		var resp user.User
		requireNoError(t, json.NewDecoder(rr.Body).Decode(&resp))
		assert.Equal(t, "Alice", resp.Name)
		assert.Equal(t, "alice@example.com", resp.Email)
		svc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		svc.ExpectedCalls = nil

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString("not json"))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		svc.AssertNotCalled(t, "Create")
	})

	t.Run("conflict", func(t *testing.T) {
		svc.ExpectedCalls = nil
		reqBody := `{"name":"Alice","email":"alice@example.com","password":"secret123"}`

		svc.On("Create", mock.Anything, mock.Anything).
			Return(nil, user.ErrConflict)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusConflict, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_GetByID(t *testing.T) {
	svc := new(mockService)
	h := user.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		expected := &user.User{ID: "test-uuid", Name: "Alice"}
		svc.On("GetByID", mock.Anything, "test-uuid").Return(expected, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/test-uuid", nil)
		req.SetPathValue("id", "test-uuid")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing-id").Return(nil, user.ErrNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/missing-id", nil)
		req.SetPathValue("id", "missing-id")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_List(t *testing.T) {
	svc := new(mockService)
	h := user.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		users := []user.User{
			{ID: "1", Name: "Alice"},
			{ID: "2", Name: "Bob"},
		}
		svc.On("List", mock.Anything, pagination.Params{Page: 1, Limit: 20, Offset: 0}).Return(users, 2, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		rr := httptest.NewRecorder()

		h.List(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp pagination.Response
		requireNoError(t, json.NewDecoder(rr.Body).Decode(&resp))
		assert.Equal(t, 2, resp.Total)
		assert.Equal(t, 1, resp.Page)
		assert.Equal(t, 20, resp.Limit)
		assert.Equal(t, 1, resp.TotalPages)
		svc.AssertExpectations(t)
	})

	t.Run("with pagination params", func(t *testing.T) {
		svc.ExpectedCalls = nil
		users := []user.User{{ID: "1"}}
		svc.On("List", mock.Anything, pagination.Params{Page: 2, Limit: 5, Offset: 5}).Return(users, 20, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users?page=2&limit=5", nil)
		rr := httptest.NewRecorder()

		h.List(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_Update(t *testing.T) {
	svc := new(mockService)
	h := user.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		name := "Updated Name"
		reqBody := `{"name":"Updated Name"}`
		expected := &user.User{ID: "test-uuid", Name: "Updated Name"}
		svc.On("Update", mock.Anything, "test-uuid", user.UpdateUserRequest{Name: &name}).
			Return(expected, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/test-uuid", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "test-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		name := "X"
		svc.On("Update", mock.Anything, "missing-id", user.UpdateUserRequest{Name: &name}).
			Return(nil, user.ErrNotFound)

		reqBody := `{"name":"X"}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/missing-id", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "missing-id")
		req = withAuthContext(req, "missing-id", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("conflict", func(t *testing.T) {
		svc.ExpectedCalls = nil
		email := "taken@example.com"
		svc.On("Update", mock.Anything, "test-uuid", user.UpdateUserRequest{Email: &email}).
			Return(nil, user.ErrConflict)

		reqBody := `{"email":"taken@example.com"}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/test-uuid", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "test-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusConflict, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil

		reqBody := `{"name":"X"}`
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/other-uuid", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "other-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}

func TestHandler_Delete(t *testing.T) {
	svc := new(mockService)
	h := user.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("Delete", mock.Anything, "test-uuid").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/test-uuid", nil)
		req.SetPathValue("id", "test-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleAdmin)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("Delete", mock.Anything, "missing-id").Return(user.ErrNotFound)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/missing-id", nil)
		req.SetPathValue("id", "missing-id")
		req = withAuthContext(req, "missing-id", middleware.RoleAdmin)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("self delete as user", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("Delete", mock.Anything, "test-uuid").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/test-uuid", nil)
		req.SetPathValue("id", "test-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/other-uuid", nil)
		req.SetPathValue("id", "other-uuid")
		req = withAuthContext(req, "test-uuid", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func withAuthContext(r *http.Request, userID, role string) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	ctx = context.WithValue(ctx, middleware.RoleKey, role)
	return r.WithContext(ctx)
}
