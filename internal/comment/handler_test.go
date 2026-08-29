package comment_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bymaul/go-crud/internal/comment"
	"github.com/bymaul/go-crud/internal/middleware"
	"github.com/bymaul/go-crud/internal/pagination"
)

type mockService struct {
	mock.Mock
}

func (m *mockService) Create(ctx context.Context, req comment.CreateCommentRequest) (*comment.Comment, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*comment.Comment), args.Error(1)
}

func (m *mockService) GetByID(ctx context.Context, id string) (*comment.Comment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*comment.Comment), args.Error(1)
}

func (m *mockService) ListByPostID(ctx context.Context, postID string, params pagination.Params) ([]comment.Comment, int, error) {
	args := m.Called(ctx, postID, params)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]comment.Comment), args.Int(1), args.Error(2)
}

func (m *mockService) Update(ctx context.Context, id string, req comment.UpdateCommentRequest) (*comment.Comment, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*comment.Comment), args.Error(1)
}

func (m *mockService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func withAuthContext(r *http.Request, userID, role string) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
	ctx = context.WithValue(ctx, middleware.RoleKey, role)
	return r.WithContext(ctx)
}

func TestHandler_Create(t *testing.T) {
	svc := new(mockService)
	h := comment.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		reqBody := `{"post_id":"post-1","body":"Great post!"}`
		expected := &comment.Comment{ID: "c-1", PostID: "post-1", Body: "Great post!"}
		svc.On("Create", mock.Anything, comment.CreateCommentRequest{
			PostID: "post-1", UserID: "user-1", Body: "Great post!",
		}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		svc.ExpectedCalls = nil

		req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", bytes.NewBufferString("bad"))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		svc.AssertNotCalled(t, "Create")
	})

	t.Run("invalid post", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("Create", mock.Anything, mock.Anything).Return(nil, comment.ErrInvalidPost)

		reqBody := `{"post_id":"invalid","body":"Hi"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/comments", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestHandler_GetByID(t *testing.T) {
	svc := new(mockService)
	h := comment.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		expected := &comment.Comment{ID: "c-1", Body: "Nice"}
		svc.On("GetByID", mock.Anything, "c-1").Return(expected, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/c-1", nil)
		req.SetPathValue("id", "c-1")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, comment.ErrNotFound)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/comments/missing", nil)
		req.SetPathValue("id", "missing")
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})
}

func TestHandler_ListByPostID(t *testing.T) {
	svc := new(mockService)
	h := comment.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		comments := []comment.Comment{{ID: "1"}, {ID: "2"}}
		svc.On("ListByPostID", mock.Anything, "post-1", pagination.Params{Page: 1, Limit: 20, Offset: 0}).Return(comments, 2, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/comments?post_id=post-1", nil)
		rr := httptest.NewRecorder()

		h.ListByPostID(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("missing post_id", func(t *testing.T) {
		svc.ExpectedCalls = nil

		req := httptest.NewRequest(http.MethodGet, "/api/v1/comments", nil)
		rr := httptest.NewRecorder()

		h.ListByPostID(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		svc.AssertNotCalled(t, "ListByPostID")
	})
}

func TestHandler_Update(t *testing.T) {
	svc := new(mockService)
	h := comment.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		body := "Updated body"
		existing := &comment.Comment{ID: "c-1", UserID: "user-1", Body: "Old"}
		expected := &comment.Comment{ID: "c-1", UserID: "user-1", Body: "Updated body"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)
		svc.On("Update", mock.Anything, "c-1", comment.UpdateCommentRequest{Body: &body}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/comments/c-1", bytes.NewBufferString(`{"body":"Updated body"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, comment.ErrNotFound)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/comments/missing", bytes.NewBufferString(`{"body":"X"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "missing")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &comment.Comment{ID: "c-1", UserID: "other-user", Body: "Old"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/comments/c-1", bytes.NewBufferString(`{"body":"X"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("success as editor", func(t *testing.T) {
		svc.ExpectedCalls = nil
		body := "Updated body"
		existing := &comment.Comment{ID: "c-1", UserID: "other-user", Body: "Old"}
		expected := &comment.Comment{ID: "c-1", UserID: "other-user", Body: "Updated body"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)
		svc.On("Update", mock.Anything, "c-1", comment.UpdateCommentRequest{Body: &body}).Return(expected, nil)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/comments/c-1", bytes.NewBufferString(`{"body":"Updated body"}`))
		req.Header.Set("Content-Type", "application/json")
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleEditor)
		rr := httptest.NewRecorder()

		h.Update(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		svc.AssertExpectations(t)
	})
}

func TestHandler_Delete(t *testing.T) {
	svc := new(mockService)
	h := comment.NewHandler(svc)

	t.Run("success", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &comment.Comment{ID: "c-1", UserID: "user-1"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)
		svc.On("Delete", mock.Anything, "c-1").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/c-1", nil)
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		svc.ExpectedCalls = nil
		svc.On("GetByID", mock.Anything, "missing").Return(nil, comment.ErrNotFound)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/missing", nil)
		req.SetPathValue("id", "missing")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("forbidden", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &comment.Comment{ID: "c-1", UserID: "other-user"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/c-1", nil)
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleUser)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusForbidden, rr.Code)
	})

	t.Run("success as editor", func(t *testing.T) {
		svc.ExpectedCalls = nil
		existing := &comment.Comment{ID: "c-1", UserID: "other-user"}
		svc.On("GetByID", mock.Anything, "c-1").Return(existing, nil)
		svc.On("Delete", mock.Anything, "c-1").Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/c-1", nil)
		req.SetPathValue("id", "c-1")
		req = withAuthContext(req, "user-1", middleware.RoleEditor)
		rr := httptest.NewRecorder()

		h.Delete(rr, req)

		assert.Equal(t, http.StatusNoContent, rr.Code)
		svc.AssertExpectations(t)
	})
}
