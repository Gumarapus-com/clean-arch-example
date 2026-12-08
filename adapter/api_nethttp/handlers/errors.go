package handlers

import (
	"clean_arch_starter/adapter/api_nethttp/presenter"
	"clean_arch_starter/internal/domain"
	"encoding/json"
	"errors"
	"net/http"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func (e ErrorResponse) Error() string {
	return e.Message
}

var (
	ErrUnprocessableEntity = errors.New("unprocessabele entity")
	// ErrInvalidRequest = errors.New("unprocessabele entity")
)

func fromDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		w.WriteHeader(http.StatusUnauthorized)
	case errors.Is(err, domain.ErrNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, ErrUnprocessableEntity):
		w.WriteHeader(http.StatusUnprocessableEntity)
	default:
		w.WriteHeader(http.StatusInternalServerError)
	}

	json.NewEncoder(w).Encode(presenter.ErrorResponse{Message: err.Error()})
}
