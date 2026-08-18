package post

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/user"
)

var validate = validator.New()

type Service interface {
	Create(ctx context.Context, req CreatePostRequest) (*Post, error)
	GetByID(ctx context.Context, id string) (*Post, error)
	List(ctx context.Context, params pagination.Params) ([]Post, int, error)
	ListByUserID(ctx context.Context, userID string, params pagination.Params) ([]Post, int, error)
	Update(ctx context.Context, id string, req UpdatePostRequest) (*Post, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo     Repository
	userRepo userExistencer
}

type userExistencer interface {
	GetByID(ctx context.Context, id string) (*user.User, error)
}

func NewService(repo Repository, userRepo userExistencer) Service {
	return &service{repo: repo, userRepo: userRepo}
}

func (s *service) Create(ctx context.Context, req CreatePostRequest) (*Post, error) {
	if err := validate.Struct(req); err != nil {
		return nil, &ValidationError{Errors: translateErrors(err)}
	}

	if _, err := s.userRepo.GetByID(ctx, req.UserID); err != nil {
		return nil, fmt.Errorf("user %s: %w", req.UserID, ErrInvalidUser)
	}

	p := &Post{
		UserID:  req.UserID,
		Title:   req.Title,
		Content: req.Content,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Post, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) List(ctx context.Context, params pagination.Params) ([]Post, int, error) {
	return s.repo.List(ctx, params.Offset, params.Limit)
}

func (s *service) ListByUserID(ctx context.Context, userID string, params pagination.Params) ([]Post, int, error) {
	return s.repo.ListByUserID(ctx, userID, params.Offset, params.Limit)
}

func (s *service) Update(ctx context.Context, id string, req UpdatePostRequest) (*Post, error) {
	if err := validate.Struct(req); err != nil {
		return nil, &ValidationError{Errors: translateErrors(err)}
	}

	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		p.Title = *req.Title
	}
	if req.Content != nil {
		p.Content = *req.Content
	}

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}

	return p, nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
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
