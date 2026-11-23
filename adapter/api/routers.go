package api

import (
	"net/http"

	"clean_arch_starter/adapter/api/handlers"
	"clean_arch_starter/adapter/api/middleware"
	"clean_arch_starter/internal/usecase"
)

func NewWebAPIApp(apikeySrv usecase.ApiKeyService, todoSrv usecase.TodoService, userSrv usecase.UserService) *http.ServeMux {
	// router := http.NewServeMux()

	// 	router.HandleFunc("POST /todo_list", handlers.CreateTodoHandler(todoSrv))
	// 	router.HandleFunc("GET /todo_list", handlers.GetAllTodosHandler(todoSrv))
	// 	router.HandleFunc("GET /todo_list/{id}", handlers.GetOneTodoHandler(todoSrv))
	// 	router.HandleFunc("PUT /todo_list/{id}", handlers.TodoSetAsDoneHandler(todoSrv))
	//
	// 	router.HandleFunc("POST /users", handlers.CreateUserHandler(userSrv))
	// 	router.HandleFunc("GET /users", handlers.GetAllUser(userSrv))
	// 	router.HandleFunc("GET /users/{email}", handlers.GetUserByEmail(userSrv))

	// Non auth filtered handlers
	root_routers := http.NewServeMux()
	root_routers.HandleFunc("POST /register", handlers.Register(userSrv))
	root_routers.HandleFunc("POST /login", handlers.Login(userSrv, apikeySrv))
	// Register
	// Login

	// Auth filtered handlers
	auth_middleware := middleware.ApiKeyAuthentication(apikeySrv)

	auth_required_routers := http.NewServeMux()
	auth_required_routers.Handle("GET /profile", handlers.GetProfileHandler(userSrv))
	// Logout
	// Get User
	// Create TodoList
	// Get TodoList
	// SetDone TodoList

	root_routers.Handle("/", auth_middleware(auth_required_routers))

	return root_routers
}
