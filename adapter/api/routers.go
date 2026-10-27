package api

import (
	"net/http"

	"clean_arch_starter/adapter/api/handlers"
	"clean_arch_starter/pkg/usecase"
)

func NewWebAPIApp(todoSrv usecase.TodoListService, userSrv usecase.UserService) *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("POST /todo_list", handlers.CreateTodoHandler(todoSrv))
	router.HandleFunc("GET /todo_list", handlers.GetAllTodosHandler(todoSrv))
	router.HandleFunc("GET /todo_list/{id}", handlers.GetOneTodoHandler(todoSrv))
	router.HandleFunc("PUT /todo_list/{id}", handlers.TodoSetAsDoneHandler(todoSrv))

	router.HandleFunc("POST /users", handlers.CreateUserHandler(userSrv))
	router.HandleFunc("GET /users", handlers.GetAllUser(userSrv))
	router.HandleFunc("GET /users/{email}", handlers.GetUserByEmail(userSrv))

	return router
}
