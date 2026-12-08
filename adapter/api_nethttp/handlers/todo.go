package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"clean_arch_starter/adapter/api_nethttp/middleware"
	"clean_arch_starter/internal/usecase"
)

func CreateTodoHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateTodoInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			fromDomainError(w, ErrUnprocessableEntity)
			return
		}

		apikey := middleware.GetApiKeyFromContext(r.Context())
		jsonReq.UserID = int(apikey.UserID)

		ctx := context.Background()

		todo, err := uc.Create(ctx, jsonReq)
		if err != nil {
			fromDomainError(w, err)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(&todo)

	}
}

func GetOneTodoHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		todoIdStr := r.PathValue("id")

		todoId, err := strconv.Atoi(todoIdStr)
		if err != nil {
			fromDomainError(w, ErrUnprocessableEntity)
			return
		}

		ctx := context.Background()
		todo, err := uc.Get(ctx, todoId)
		if err != nil {
			fromDomainError(w, err)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(todo)
	}
}

func TodoSetAsDoneHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		todoIdStr := r.PathValue("id")

		todoId, err := strconv.Atoi(todoIdStr)
		if err != nil {
			fromDomainError(w, ErrUnprocessableEntity)
			return
		}

		ctx := context.Background()
		if err := uc.SetAsDone(ctx, todoId); err != nil {
			fromDomainError(w, err)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Todo marked as done"})
	}
}
