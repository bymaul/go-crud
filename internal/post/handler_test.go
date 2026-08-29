package post_test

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
	"github.com/bymaul/go-crud/internal/post"
)

type mockService struct {
	mock.Mock
}

func (m *mockService) Create(ctx context.Context, req post.CreatePostRequest) (*post.Post, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*post.Post), args.Error(1)
}

func (m *mockService) GetByID(ctx context.Context, id string) (*post.Post, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*post.Post), args.Error(1)
}

func (m *mockService) List(ctx context.Context, params pagination.Params) ([]post.Post, int, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]post.Post), args.Int(1), args.Error(2)
}

func (m *mockService) ListByUserID(ctx context.Context, userID string, params pagination.Params) ([]post.Post, int, error) {
	args := m.Called(ctx, userID, params)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]post.Post), args.Int(1), args.Error(2)
}

func (m *mockService) Update(ctx context.Context, id string, req post.UpdatePostRequest) (*post.Post, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*post.Post), args.Error(1)
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestHandler_Create(t *testing.T) {
	svc := new(mockService)
	h := post.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		reqBody := `{"title":"Hello","content":"World"}`
		expected := &post.Post{ID: "post-1", Title: "Hello", Content: "World", CreatedAt: time.Now(), UpdatedAt: time.Now()}
		svc.On("Create", mock.Anything, post.CreatePostRequest{
			UserID: "user-1", Title: "Hello", Content: "World",
		}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		svc.ExpectedCalls = nil

		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", bytes.NewBufferString("invalid"))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		svc.AssertNotCalled(t, "Create")
	})

	t.Run("invalid user", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("Create", mock.Anything, mock.Anything).Return(nil, post.ErrInvalidUser)

		reqBody := `{"title":"Hello","content":"World"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req = withAuthContext(req, "invalid-user", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestHandler_GetByID(t *testing.T) {
	svc := new(mockService)
	h := post.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		expected := &post.Post{ID: "post-1", Title: "Hello"}
		svc.On("GetByID", mock.Anything, "post-1").Return(expected, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/posts/post-1", nil)
		req.SetPathValue("id", "post-1")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, post.ErrNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/posts/missing", nil)
		req.SetPathValue("id", "missing")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestHandler_List(t *testing.T) {
	svc := new(mockService)
	h := post.NewHandler(svc)

	t.Run("all posts", func(t *testing.T) {
		svc.ExpectedCalls = nil
		posts := []post.Post{{ID: "1"}, {ID: "2"}}
		svc.On("List", mock.Anything, pagination.Params{Page: 1, Limit: 20, Offset: 0}).Return(posts, 2, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
		rr := httptest.NewRecorder()

		h.List(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("by user_id", func(t *testing.T) {
		svc.ExpectedCalls = nil
		posts := []post.Post{{ID: "1", UserID: "user-1"}}
		svc.On("ListByUserID", mock.Anything, "user-1", pagination.Params{Page: 1, Limit: 20, Offset: 0}).Return(posts, 1, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/posts?user_id=user-1", nil)
		rr := httptest.NewRecorder()

		h.List(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_Update(t *testing.T) {
	svc := new(mockService)
	h := post.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		title := "Updated"
		reqBody := `{"title":"Updated"}`
		existing := &post.Post{ID: "post-1", UserID: "user-1", Title: "Old"}
		expected := &post.Post{ID: "post-1", UserID: "user-1", Title: "Updated"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)
		svc.On("Update", mock.Anything, "post-1", post.UpdatePostRequest{Title: &title}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/post-1", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, post.ErrNotFound)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/missing", bytes.NewBufferString(`{"title":"X"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "missing")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &post.Post{ID: "post-1", UserID: "other-user", Title: "Old"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/post-1", bytes.NewBufferString(`{"title":"X"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("success as editor", func(t *testing.T) {
		svc.ExpectedCalls = nil
		title := "Updated"
		existing := &post.Post{ID: "post-1", UserID: "other-user", Title: "Old"}
		expected := &post.Post{ID: "post-1", UserID: "other-user", Title: "Updated"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)
		svc.On("Update", mock.Anything, "post-1", post.UpdatePostRequest{Title: &title}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/posts/post-1", bytes.NewBufferString(`{"title":"Updated"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleEditor)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_Delete(t *testing.T) {
	svc := new(mockService)
	h := post.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &post.Post{ID: "post-1", UserID: "user-1"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)
		svc.On("Delete", mock.Anything, "post-1").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/post-1", nil)
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, post.ErrNotFound)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/missing", nil)
		req.SetPathValue("id", "missing")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &post.Post{ID: "post-1", UserID: "other-user"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/post-1", nil)
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("success as editor", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &post.Post{ID: "post-1", UserID: "other-user"}
		svc.On("GetByID", mock.Anything, "post-1").Return(existing, nil)
		svc.On("Delete", mock.Anything, "post-1").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/posts/post-1", nil)
		req.SetPathValue("id", "post-1")
		req = withAuthContext(req, "user-1", middleware.RoleEditor)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func decodeJSON(t *testing.T, data []byte, v any) {
	t.Helper()
	requireNoError(t, json.Unmarshal(data, v))
}

func withAuthContext(r *http.Request, userID, role string) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	ctx = context.WithValue(ctx, middleware.RoleKey, role)
	return r.WithContext(ctx)
}
