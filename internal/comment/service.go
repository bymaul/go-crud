package comment

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/post"
)

var validate = validator.New()

type Service interface {
	Create(ctx context.Context, req CreateCommentRequest) (*Comment, error)
	GetByID(ctx context.Context, id string) (*Comment, error)
	ListByPostID(ctx context.Context, postID string, params pagination.Params) ([]Comment, int, error)
	Update(ctx context.Context, id string, req UpdateCommentRequest) (*Comment, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo     Repository
	postRepo postExistencer
}

type postExistencer interface {
	GetByID(ctx context.Context, id string) (*post.Post, error)
}

func NewService(repo Repository, postRepo postExistencer) Service {
	return &service{repo: repo, postRepo: postRepo}
}

func (s *service) Create(ctx context.Context, req CreateCommentRequest) (*Comment, error) {
	if err := validate.Struct(req); err != nil {
		return nil, &ValidationError{Errors: translateErrors(err)}
	}

	if _, err := s.postRepo.GetByID(ctx, req.PostID); err != nil {
		return nil, fmt.Errorf("post %s: %w", req.PostID, ErrInvalidPost)
	}

	c := &Comment{
		PostID: req.PostID,
		UserID: req.UserID,
		Body:   req.Body,
	}

	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Comment, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) ListByPostID(ctx context.Context, postID string, params pagination.Params) ([]Comment, int, error) {
	return s.repo.ListByPostID(ctx, postID, params.Offset, params.Limit)
}

func (s *service) Update(ctx context.Context, id string, req UpdateCommentRequest) (*Comment, error) {
	if err := validate.Struct(req); err != nil {
		return nil, &ValidationError{Errors: translateErrors(err)}
	}

	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Body != nil {
		c.Body = *req.Body
	}

	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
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
