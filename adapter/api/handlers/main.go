package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"clean_arch_starter/adapter/api/presenter"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/repository"
	"clean_arch_starter/internal/usecase"
)

func Register(userUC usecase.UserService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateUserInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(ErrInvalidRequest)
			return
		}

		ctx := context.Background()
		user, err := userUC.CreateUser(ctx, jsonReq)
		if err != nil {
			if errors.Is(err, repository.ErrDuplicateData) {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(FromDomainErr(err))
			} else {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(ErrServerError)
			}
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&user)
	}
}

func Login(userUC usecase.UserService, apikeyUC usecase.ApiKeyService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.LoginInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(ErrInvalidRequest)
			return
		}

		// Get user
		ctx := context.Background()
		user, err := userUC.GetUserByEmail(ctx, jsonReq.Email)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(ErrLoginFailed)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrServerError)
			return
		}

		// Check password
		if !user.CheckPassword(jsonReq.Password) {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(domain.ErrInvalidCredentials)
			return
		}

		// Create apikey
		apikey, err := apikeyUC.Create(ctx, user.Id)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrServerError)
			return
		}

		// Give response
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(&presenter.LoginResponse{ApiKey: apikey.Apikey})
		return
	}
}
