package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"clean_arch_starter/pkg/usecase"
)

func CreateUserHandler(uc usecase.UserService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateUserInput
		json.NewDecoder(r.Body).Decode(&jsonReq)

		ctx := context.Background()
		user, err := uc.CreateUser(ctx, jsonReq)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
		} else {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(&user)
		}
	}
}

func GetUserByEmail(uc usecase.UserService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		email := r.PathValue("email")

		user, err := uc.GetUserByEmail(context.Background(), email)
		if err != nil {
			if err.Error() == "Not found" {
				w.WriteHeader(http.StatusNotFound)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(user)
	}
}

func GetAllUser(uc usecase.UserService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		users, err := uc.GetAllUser(context.Background())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(users)
	}
}
