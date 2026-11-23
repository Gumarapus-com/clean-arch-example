package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"clean_arch_starter/adapter/api/middleware"
	"clean_arch_starter/internal/usecase"
)

func CreateTodoHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateTodoInput
		if err := json.NewDecoder(r.Body).Decode(&jsonReq); err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(ErrInvalidRequest)
			return
		}

		apikey := middleware.GetApiKeyFromContext(r.Context())
		jsonReq.UserID = int(apikey.UserID)

		ctx := context.Background()
		todo, err := uc.Create(ctx, jsonReq)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
		} else {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(&todo)
		}
	}
}

func GetOneTodoHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		todoIdStr := r.PathValue("id")

		todoId, err := strconv.Atoi(todoIdStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Message: "Invalid ID"})
			return
		}

		ctx := context.Background()
		todo, err := uc.Get(ctx, todoId)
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
		json.NewEncoder(w).Encode(todo)
	}
}

func TodoSetAsDoneHandler(uc usecase.TodoService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		todoIdStr := r.PathValue("id")

		todoId, err := strconv.Atoi(todoIdStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Message: "Invalid ID"})
			return
		}

		ctx := context.Background()
		if err := uc.SetAsDone(ctx, todoId); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Todo marked as done"})
	}
}
