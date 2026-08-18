package post

import (
	"errors"
	"time"
)

var (
	ErrNotFound      = errors.New("post not found")
	ErrInvalidUser   = errors.New("invalid user_id")
)

type Post struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreatePostRequest struct {
	UserID  string `json:"user_id"  validate:"required,uuid"`
	Title   string `json:"title"    validate:"required,min=1,max=255"`
	Content string `json:"content"  validate:"required"`
}

type UpdatePostRequest struct {
	Title   *string `json:"title,omitempty"   validate:"omitempty,min=1,max=255"`
	Content *string `json:"content,omitempty" validate:"omitempty"`
}

type ValidationError struct {
	Errors map[string]string `json:"fields"`
}

func (e *ValidationError) Error() string {
	return "validation failed"
}
