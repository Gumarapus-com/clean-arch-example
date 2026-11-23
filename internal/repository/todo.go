package repository

import (
	"clean_arch_starter/internal/domain"
	"context"
)

// This interface should be implemented by infrastructure repository
type TodoListRepository interface {
	// Create new TodoList
	Create(context.Context, *domain.Todo) error
	// Get a TodoList
	GetOne(context.Context, int) (*domain.Todo, error)
	// Get user's TodoList
	GetListByUserId(context.Context, int) ([]*domain.Todo, error)
	// Set a TodoList as done
	SetAsDone(context.Context, int) error
}
