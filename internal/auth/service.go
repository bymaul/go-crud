package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	"github.com/bymaul/go-crud/internal/user"
)

var validate = validator.New()

type userReader interface {
	GetByID(ctx context.Context, id string) (*user.User, error)
	GetByEmail(ctx context.Context, email string) (*user.User, error)
}

type userCreator interface {
	Create(ctx context.Context, req user.CreateUserRequest) (*user.User, error)
}

type tokenStore interface {
	SaveRefreshToken(ctx context.Context, userID, token string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, token string) (string, error)
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteUserRefreshTokens(ctx context.Context, userID string) error
}

type Service struct {
	userReader userReader
	userCreator userCreator
	tokenStore tokenStore
	secret     string
	accessExp  time.Duration
	refreshExp time.Duration
}

func NewService(ur userReader, uc userCreator, ts tokenStore, secret string, accessExp, refreshExp time.Duration) *Service {
	return &Service{
		userReader:  ur,
		userCreator: uc,
		tokenStore:  ts,
		secret:      secret,
		accessExp:   accessExp,
		refreshExp:  refreshExp,
	}
}

func (s *Service) Register(ctx context.Context, req user.CreateUserRequest) (*user.User, error) {
	if err := validate.Struct(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	u, err := s.userCreator.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	slog.Info("user registered", slog.String("user_id", u.ID))
	return u, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*TokenPair, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if err := validate.Struct(req); err != nil {
		return nil, &user.ValidationError{Errors: translateErrors(err)}
	}

	u, err := s.userReader.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.generateTokenPair(ctx, u.ID, u.Email, u.Role)
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (*TokenPair, error) {
	if err := validate.Struct(req); err != nil {
		return nil, ErrInvalidToken
	}

	if _, err := ValidateToken(req.RefreshToken, s.secret, "refresh"); err != nil {
		return nil, ErrInvalidToken
	}

	storedUserID, err := s.tokenStore.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	u, err := s.userReader.GetByID(ctx, storedUserID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if err := s.tokenStore.DeleteRefreshToken(ctx, req.RefreshToken); err != nil {
		return nil, ErrInvalidToken
	}

	return s.generateTokenPair(ctx, u.ID, u.Email, u.Role)
}

func (s *Service) ValidateAccessToken(tokenStr string) (*Claims, error) {
	return ValidateToken(tokenStr, s.secret, "access")
}

func (s *Service) generateTokenPair(ctx context.Context, userID, email, role string) (*TokenPair, error) {
	accessToken, err := GenerateAccessToken(userID, email, role, s.secret, s.accessExp)
	if err != nil {
		return nil, fmt.Errorf("generating access token: %w", err)
	}

	refreshToken, err := GenerateRefreshToken(s.secret, s.refreshExp)
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	if err := s.tokenStore.SaveRefreshToken(ctx, userID, refreshToken, time.Now().Add(s.refreshExp)); err != nil {
		return nil, fmt.Errorf("saving refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func translateErrors(err error) map[string]string {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return map[string]string{"error": err.Error()}
	}

	result := make(map[string]string, len(validationErrors))
	for _, e := range validationErrors {
		result[e.Field()] = e.Tag()
	}
	return result
}
