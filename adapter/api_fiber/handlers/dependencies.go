package handlers

import "clean_arch_starter/internal/usecase"

type UseCasesDependencies struct {
	ApiKeyService usecase.ApiKeyService
	UserService   usecase.UserService
	TodoService   usecase.TodoService
}
