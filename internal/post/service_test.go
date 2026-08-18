package post_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/post"
	"github.com/bymaul/go-crud/internal/user"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(ctx context.Context, p *post.Post) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*post.Post, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*post.Post), args.Error(1)
}

func (m *mockRepo) List(ctx context.Context, offset, limit int) ([]post.Post, int, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]post.Post), args.Int(1), args.Error(2)
}

func (m *mockRepo) ListByUserID(ctx context.Context, userID string, offset, limit int) ([]post.Post, int, error) {
	args := m.Called(ctx, userID, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]post.Post), args.Int(1), args.Error(2)
}

func (m *mockRepo) Update(ctx context.Context, p *post.Post) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type stubUserExistencer struct{}

func (s *stubUserExistencer) GetByID(ctx context.Context, id string) (*user.User, error) {
	return &user.User{ID: id}, nil
}

type failingUserExistencer struct{}

func (f *failingUserExistencer) GetByID(ctx context.Context, id string) (*user.User, error) {
	return nil, user.ErrNotFound
}

func TestService_Create_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, &stubUserExistencer{})

	repo.On("Create", mock.Anything, mock.AnythingOfType("*post.Post")).Return(nil)

	req := post.CreatePostRequest{UserID: "00000000-0000-0000-0000-000000000001", Title: "Hello", Content: "World"}
	p, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "Hello", p.Title)
	repo.AssertExpectations(t)
}

func TestService_Create_InvalidUser(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, &failingUserExistencer{})

	req := post.CreatePostRequest{UserID: "00000000-0000-0000-0000-000000000099", Title: "Hello", Content: "World"}
	_, err := svc.Create(context.Background(), req)

	assert.ErrorIs(t, err, post.ErrInvalidUser)
	repo.AssertNotCalled(t, "Create")
}

func TestService_Create_Validation(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, nil)

	t.Run("missing title", func(t *testing.T) {
		req := post.CreatePostRequest{UserID: "00000000-0000-0000-0000-000000000001", Content: "World"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &post.ValidationError{}, err)
	})

	t.Run("missing user_id", func(t *testing.T) {
		req := post.CreatePostRequest{Title: "Hello", Content: "World"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &post.ValidationError{}, err)
	})
}

func TestService_GetByID(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, nil)

	expected := &post.Post{ID: "123", Title: "Hello"}
	repo.On("GetByID", mock.Anything, "123").Return(expected, nil)

	p, err := svc.GetByID(context.Background(), "123")

	require.NoError(t, err)
	assert.Equal(t, "Hello", p.Title)
}

func TestService_List(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, nil)

	posts := []post.Post{{ID: "1"}, {ID: "2"}}
	repo.On("List", mock.Anything, 0, 20).Return(posts, 2, nil)

	params := pagination.Params{Page: 1, Limit: 20, Offset: 0}
	result, total, err := svc.List(context.Background(), params)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 2, total)
}

func TestService_Update(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, nil)

	existing := &post.Post{ID: "123", Title: "Old", Content: "Old content"}
	repo.On("GetByID", mock.Anything, "123").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*post.Post")).Return(nil)

	title := "New"
	req := post.UpdatePostRequest{Title: &title}
	p, err := svc.Update(context.Background(), "123", req)

	require.NoError(t, err)
	assert.Equal(t, "New", p.Title)
}

func TestService_Delete(t *testing.T) {
	repo := new(mockRepo)
	svc := post.NewService(repo, nil)

	repo.On("Delete", mock.Anything, "123").Return(nil)

	err := svc.Delete(context.Background(), "123")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
