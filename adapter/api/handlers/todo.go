package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"clean_arch_starter/pkg/usecase"
)

func CreateTodoHandler(uc usecase.TodoListService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var jsonReq usecase.CreateTodoInput
		json.NewDecoder(r.Body).Decode(&jsonReq)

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

func GetOneTodoHandler(uc usecase.TodoListService) func(w http.ResponseWriter, r *http.Request) {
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
		todo, err := uc.Get(ctx, int64(todoId))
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

func GetAllTodosHandler(uc usecase.TodoListService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		ctx := context.Background()
		todoList, err := uc.GetAll(ctx)

		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(todoList)
	}
}

func TodoSetAsDoneHandler(uc usecase.TodoListService) func(w http.ResponseWriter, r *http.Request) {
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
		if err := uc.SetAsDone(ctx, int64(todoId)); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ErrorResponse{Message: "Todo marked as done"})
	}
}
