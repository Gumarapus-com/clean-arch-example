package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"clean_arch_starter/adapter/api_nethttp/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/usecase"
)

func Register(userUC usecase.UserService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateUserInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			fromDomainError(w, ErrUnprocessableEntity)
			return
		}

		ctx := context.Background()
		user, err := userUC.CreateUser(ctx, jsonReq)
		if err != nil {
			fmt.Errorf("[Register]: %w", err)
			fromDomainError(w, err)
			return
		}
		fmt.Printf("[Register]: req: %+v\n", jsonReq)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&user)
	}
}

func Login(userUC usecase.UserService, apikeyUC usecase.ApiKeyService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.LoginInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			fromDomainError(w, ErrUnprocessableEntity)
			return
		}

		// Get user
		ctx := context.Background()
		user, err := userUC.GetUserByEmail(ctx, jsonReq.Email)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				fromDomainError(w, domain.ErrInvalidCredentials)
				return
			}
			fromDomainError(w, domain.ErrInternalServer)
			return
		}

		// Check password
		if !user.CheckPassword(jsonReq.Password) {
			fromDomainError(w, domain.ErrInvalidCredentials)
			return
		}

		// Create apikey
		apikey, err := apikeyUC.Create(ctx, user.Id)
		if err != nil {
			fromDomainError(w, err)
			return
		}

		// Give response
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(&presenter.LoginResponse{ApiKey: apikey.Apikey})
		return
	}
}
