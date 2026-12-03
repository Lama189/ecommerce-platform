package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
)

// ErrorResponse represents a standard JSON error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// SendJSON writes a JSON response with the given status code.
func SendJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(data)
}

// SendError writes a JSON error response with the given status code.
func SendError(w http.ResponseWriter, statusCode int, message string) {
	SendJSON(w, statusCode, ErrorResponse{Error: message})
}

// HandleDomainError maps domain errors to HTTP status codes and writes an ErrorResponse.
func HandleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		SendError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		SendError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		SendError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		SendError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrConflict):
		SendError(w, http.StatusConflict, err.Error())
	default:
		SendError(w, http.StatusInternalServerError, "internal server error")
	}
}
