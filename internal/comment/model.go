package comment

import (
	"errors"
	"time"
)

var (
	ErrNotFound  = errors.New("comment not found")
	ErrInvalidPost = errors.New("invalid post_id")
)

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCommentRequest struct {
	PostID string `json:"post_id" validate:"required,uuid"`
	UserID string `json:"user_id" validate:"required,uuid"`
	Body   string `json:"body"    validate:"required"`
}

type UpdateCommentRequest struct {
	Body *string `json:"body,omitempty" validate:"omitempty"`
}

type ValidationError struct {
	Errors map[string]string `json:"fields"`
}

func (e *ValidationError) Error() string {
	return "validation failed"
}
