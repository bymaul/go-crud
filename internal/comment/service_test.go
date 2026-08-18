package comment_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/comment"
	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/post"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(ctx context.Context, c *comment.Comment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*comment.Comment, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*comment.Comment), args.Error(1)
}

func (m *mockRepo) ListByPostID(ctx context.Context, postID string, offset, limit int) ([]comment.Comment, int, error) {
	args := m.Called(ctx, postID, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]comment.Comment), args.Int(1), args.Error(2)
}

func (m *mockRepo) Update(ctx context.Context, c *comment.Comment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type stubPostExistencer struct{}

func (s *stubPostExistencer) GetByID(ctx context.Context, id string) (*post.Post, error) {
	return &post.Post{ID: id}, nil
}

type failingPostExistencer struct{}

func (f *failingPostExistencer) GetByID(ctx context.Context, id string) (*post.Post, error) {
	return nil, post.ErrNotFound
}

func TestService_Create_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, &stubPostExistencer{})

	repo.On("Create", mock.Anything, mock.AnythingOfType("*comment.Comment")).Return(nil)

	req := comment.CreateCommentRequest{PostID: "00000000-0000-0000-0000-000000000001", UserID: "00000000-0000-0000-0000-000000000002", Body: "Great!"}
	c, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "Great!", c.Body)
	repo.AssertExpectations(t)
}

func TestService_Create_InvalidPost(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, &failingPostExistencer{})

	req := comment.CreateCommentRequest{PostID: "00000000-0000-0000-0000-000000000099", UserID: "00000000-0000-0000-0000-000000000002", Body: "Hi"}
	_, err := svc.Create(context.Background(), req)

	assert.ErrorIs(t, err, comment.ErrInvalidPost)
	repo.AssertNotCalled(t, "Create")
}

func TestService_Create_Validation(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, nil)

	t.Run("missing body", func(t *testing.T) {
		req := comment.CreateCommentRequest{PostID: "00000000-0000-0000-0000-000000000001", UserID: "00000000-0000-0000-0000-000000000002"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &comment.ValidationError{}, err)
	})

	t.Run("missing post_id", func(t *testing.T) {
		req := comment.CreateCommentRequest{UserID: "00000000-0000-0000-0000-000000000002", Body: "Hi"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &comment.ValidationError{}, err)
	})
}

func TestService_GetByID(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, nil)

	expected := &comment.Comment{ID: "c-1", Body: "Nice"}
	repo.On("GetByID", mock.Anything, "c-1").Return(expected, nil)

	c, err := svc.GetByID(context.Background(), "c-1")

	require.NoError(t, err)
	assert.Equal(t, "Nice", c.Body)
}

func TestService_ListByPostID(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, nil)

	comments := []comment.Comment{{ID: "1"}, {ID: "2"}}
	repo.On("ListByPostID", mock.Anything, "post-1", 0, 20).Return(comments, 2, nil)

	params := pagination.Params{Page: 1, Limit: 20, Offset: 0}
	result, total, err := svc.ListByPostID(context.Background(), "post-1", params)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 2, total)
}

func TestService_Update(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, nil)

	existing := &comment.Comment{ID: "c-1", Body: "Old"}
	repo.On("GetByID", mock.Anything, "c-1").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*comment.Comment")).Return(nil)

	body := "New"
	req := comment.UpdateCommentRequest{Body: &body}
	c, err := svc.Update(context.Background(), "c-1", req)

	require.NoError(t, err)
	assert.Equal(t, "New", c.Body)
}

func TestService_Delete(t *testing.T) {
	repo := new(mockRepo)
	svc := comment.NewService(repo, nil)

	repo.On("Delete", mock.Anything, "c-1").Return(nil)

	err := svc.Delete(context.Background(), "c-1")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
