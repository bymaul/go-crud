package post

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/bymaul/go-crud/internal/middleware"
	"github.com/bymaul/go-crud/internal/pagination"
	"github.com/bymaul/go-crud/internal/response"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.UserID = middleware.GetUserID(r)

	p, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			response.ValidationError(w, ve.Errors)
			return
		}
		if errors.Is(err, ErrInvalidUser) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusCreated, p)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	p, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, p)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	params := pagination.Parse(r)
	userID := r.URL.Query().Get("user_id")

	var (
		posts []Post
		total int
		err   error
	)

	if userID != "" {
		posts, total, err = h.svc.ListByUserID(r.Context(), userID, params)
	} else {
		posts, total, err = h.svc.List(r.Context(), params)
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, pagination.NewResponse(posts, params, total))
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	existing, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	userID := middleware.GetUserID(r)
	role := middleware.GetRole(r)
	if existing.UserID != userID && role != middleware.RoleAdmin && role != middleware.RoleEditor {
		response.Error(w, http.StatusForbidden, "you can only update your own posts")
		return
	}

	var req UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			response.ValidationError(w, ve.Errors)
			return
		}
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, p)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	existing, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	userID := middleware.GetUserID(r)
	role := middleware.GetRole(r)
	if existing.UserID != userID && role != middleware.RoleAdmin && role != middleware.RoleEditor {
		response.Error(w, http.StatusForbidden, "you can only delete your own posts")
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
