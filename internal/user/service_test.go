package user_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/user"
)

type mockRepo struct {
	mock.Mock
}

func (m *mockRepo) Create(ctx context.Context, u *user.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*user.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockRepo) List(ctx context.Context, offset, limit int) ([]user.User, int, error) {
	args := m.Called(ctx, offset, limit)
	if args.Get(0) == nil {
		return nil, 0, args.Error(2)
	}
	return args.Get(0).([]user.User), args.Int(1), args.Error(2)
}

func (m *mockRepo) Update(ctx context.Context, u *user.User) error {
	args := m.Called(ctx, u)
	return args.Error(0)
}

func (m *mockRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestService_Create_Success(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	repo.On("GetByEmail", mock.Anything, "alice@example.com").Return(nil, user.ErrNotFound)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)

	req := user.CreateUserRequest{Name: "Alice", Email: "alice@example.com", Password: "secret123"}
	u, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "Alice", u.Name)
	assert.Equal(t, "alice@example.com", u.Email)
	assert.NotEmpty(t, u.Password)
	assert.NotEqual(t, "secret123", u.Password)
	repo.AssertExpectations(t)
}

func TestService_Create_NormalizesEmail(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	repo.On("GetByEmail", mock.Anything, "alice@example.com").Return(nil, user.ErrNotFound)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)

	req := user.CreateUserRequest{Name: "Alice", Email: "  Alice@Example.COM  ", Password: "secret123"}
	u, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", u.Email)
	repo.AssertExpectations(t)
}

func TestService_Create_Conflict(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	existing := &user.User{ID: "existing", Email: "alice@example.com"}
	repo.On("GetByEmail", mock.Anything, "alice@example.com").Return(existing, nil)

	req := user.CreateUserRequest{Name: "Alice", Email: "alice@example.com", Password: "secret123"}
	_, err := svc.Create(context.Background(), req)

	assert.ErrorIs(t, err, user.ErrConflict)
	repo.AssertNotCalled(t, "Create")
}

func TestService_Create_Validation(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	t.Run("missing name", func(t *testing.T) {
		req := user.CreateUserRequest{Email: "a@b.com", Password: "secret123"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &user.ValidationError{}, err)
	})

	t.Run("short password", func(t *testing.T) {
		req := user.CreateUserRequest{Name: "Alice", Email: "a@b.com", Password: "short"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &user.ValidationError{}, err)
	})

	t.Run("invalid email", func(t *testing.T) {
		req := user.CreateUserRequest{Name: "Alice", Email: "not-an-email", Password: "secret123"}
		_, err := svc.Create(context.Background(), req)
		assert.Error(t, err)
		assert.IsType(t, &user.ValidationError{}, err)
	})
}

func TestService_GetByID(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	expected := &user.User{ID: "123", Name: "Bob"}
	repo.On("GetByID", mock.Anything, "123").Return(expected, nil)

	u, err := svc.GetByID(context.Background(), "123")

	require.NoError(t, err)
	assert.Equal(t, "Bob", u.Name)
}

func TestService_List(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	users := []user.User{{ID: "1"}, {ID: "2"}}
	repo.On("List", mock.Anything, 0, 20).Return(users, 2, nil)

	params := pagination.Params{Page: 1, Limit: 20, Offset: 0}
	result, total, err := svc.List(context.Background(), params)

	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, 2, total)
}

func TestService_Update(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	existing := &user.User{ID: "123", Name: "Dave", Email: "dave@test.com"}
	repo.On("GetByID", mock.Anything, "123").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)

	name := "David"
	req := user.UpdateUserRequest{Name: &name}
	u, err := svc.Update(context.Background(), "123", req)

	require.NoError(t, err)
	assert.Equal(t, "David", u.Name)
	repo.AssertExpectations(t)
}

func TestService_Delete(t *testing.T) {
	repo := new(mockRepo)
	svc := user.NewService(repo)

	repo.On("Delete", mock.Anything, "123").Return(nil)

	err := svc.Delete(context.Background(), "123")

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
