// Package httpx provides shared HTTP response helpers so every API group
// returns the consistent error/pagination shapes defined in 07-api.md.
package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"kinderos/internal/domain"
)

// ErrorBody is the consistent error envelope (07-api.md §3).
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail describes a single error response.
type ErrorDetail struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

// FieldError is a per-field validation message.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Pagination is the list-response pagination block (07-api.md §4).
type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// List is the standard list-response envelope.
type List[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// Error writes err as the standard error envelope, mapping domain errors to
// the correct HTTP status code.
func Error(c *gin.Context, err error) {
	status, code := mapError(err)
	c.JSON(status, ErrorBody{Error: ErrorDetail{Code: code, Message: err.Error()}})
}

// ValidationError writes a 400 with per-field details.
func ValidationError(c *gin.Context, fields []FieldError) {
	c.JSON(http.StatusBadRequest, ErrorBody{Error: ErrorDetail{
		Code:    "validation_error",
		Message: "Invalid request.",
		Details: fields,
	}})
}

func mapError(err error) (status int, code string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest, "validation_error"
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden, "forbidden"
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrUnauthenticated):
		return http.StatusUnauthorized, "unauthenticated"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}
