package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/bymaul/go-crud/internal/user"
)

type mockUserReader struct {
	mock.Mock
}

func (m *mockUserReader) GetByID(ctx context.Context, id string) (*user.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

func (m *mockUserReader) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

type mockUserCreator struct {
	mock.Mock
}

func (m *mockUserCreator) Create(ctx context.Context, req user.CreateUserRequest) (*user.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*user.User), args.Error(1)
}

type mockTokenStore struct {
	mock.Mock
}

func (m *mockTokenStore) SaveRefreshToken(ctx context.Context, userID, token string, expiresAt time.Time) error {
	args := m.Called(ctx, userID, token, expiresAt)
	return args.Error(0)
}

func (m *mockTokenStore) GetRefreshToken(ctx context.Context, token string) (string, error) {
	args := m.Called(ctx, token)
	return args.String(0), args.Error(1)
}

func (m *mockTokenStore) DeleteRefreshToken(ctx context.Context, token string) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

func (m *mockTokenStore) DeleteUserRefreshTokens(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func newTestService(t *testing.T, ur userReader, uc userCreator, store tokenStore) *Service {
	t.Helper()
	return NewService(ur, uc, store, "test-secret", 15*time.Minute, 168*time.Hour)
}

func hashedTestUser(email string) *user.User {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	return &user.User{
		ID: "user-1", Email: email, Role: "user", Password: string(hash),
	}
}

func TestService_Login_Refresh_RoundTrip(t *testing.T) {
	reader := new(mockUserReader)
	store := new(mockTokenStore)
	svc := newTestService(t, reader, nil, store)

	reader.On("GetByEmail", mock.Anything, "alice@example.com").Return(hashedTestUser("alice@example.com"), nil)
	store.On("SaveRefreshToken", mock.Anything, "user-1", mock.Anything, mock.Anything).Return(nil)

	pair, err := svc.Login(context.Background(), LoginRequest{Email: "alice@example.com", Password: "password"})
	require.NoError(t, err)
	require.NotEmpty(t, pair.AccessToken)
	require.NotEmpty(t, pair.RefreshToken)

	reader.On("GetByID", mock.Anything, "user-1").Return(&user.User{
		ID: "user-1", Email: "alice@example.com", Role: "user",
	}, nil)
	store.On("GetRefreshToken", mock.Anything, pair.RefreshToken).Return("user-1", nil)
	store.On("DeleteRefreshToken", mock.Anything, pair.RefreshToken).Return(nil)
	store.On("SaveRefreshToken", mock.Anything, "user-1", mock.Anything, mock.Anything).Return(nil)

	rotated, err := svc.Refresh(context.Background(), RefreshRequest{RefreshToken: pair.RefreshToken})
	require.NoError(t, err)
	require.NotEmpty(t, rotated.AccessToken)
	require.NotEmpty(t, rotated.RefreshToken)
	require.NotEqual(t, pair.RefreshToken, rotated.RefreshToken)

	store.AssertExpectations(t)
}

func TestService_Refresh_RejectsInvalidToken(t *testing.T) {
	store := new(mockTokenStore)
	svc := newTestService(t, new(mockUserReader), nil, store)

	_, err := svc.Refresh(context.Background(), RefreshRequest{RefreshToken: "not-a-jwt"})
	require.ErrorIs(t, err, ErrInvalidToken)

	_, err = svc.Refresh(context.Background(), RefreshRequest{RefreshToken: ""})
	require.ErrorIs(t, err, ErrInvalidToken)
}

func TestService_Refresh_RejectsAccessToken(t *testing.T) {
	reader := new(mockUserReader)
	store := new(mockTokenStore)
	svc := newTestService(t, reader, nil, store)

	reader.On("GetByEmail", mock.Anything, "alice@example.com").Return(hashedTestUser("alice@example.com"), nil)
	store.On("SaveRefreshToken", mock.Anything, "user-1", mock.Anything, mock.Anything).Return(nil)

	pair, err := svc.Login(context.Background(), LoginRequest{Email: "alice@example.com", Password: "password"})
	require.NoError(t, err)

	_, err = svc.Refresh(context.Background(), RefreshRequest{RefreshToken: pair.AccessToken})
	require.ErrorIs(t, err, ErrInvalidToken)
}

func TestService_Login_NormalizesEmail(t *testing.T) {
	reader := new(mockUserReader)
	store := new(mockTokenStore)
	svc := newTestService(t, reader, nil, store)

	reader.On("GetByEmail", mock.Anything, "alice@example.com").Return(hashedTestUser("alice@example.com"), nil)
	store.On("SaveRefreshToken", mock.Anything, "user-1", mock.Anything, mock.Anything).Return(nil)

	_, err := svc.Login(context.Background(), LoginRequest{Email: "  Alice@Example.COM  ", Password: "password"})

	require.NoError(t, err)
	reader.AssertCalled(t, "GetByEmail", mock.Anything, "alice@example.com")
}

func TestService_Login_PropagatesSaveError(t *testing.T) {
	reader := new(mockUserReader)
	store := new(mockTokenStore)
	svc := newTestService(t, reader, nil, store)

	reader.On("GetByEmail", mock.Anything, "alice@example.com").Return(hashedTestUser("alice@example.com"), nil)
	store.On("SaveRefreshToken", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(errors.New("db down"))

	_, err := svc.Login(context.Background(), LoginRequest{Email: "alice@example.com", Password: "password"})
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrInvalidCredentials)
}
