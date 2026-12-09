package repository

import (
	"context"

	"clean_arch_starter/internal/domain"
)

// This interface should be implemented by infrastructure repository
type TodoRepository interface {
	Create(context.Context, *domain.Todo) error
	// Get one by id
	GetOne(context.Context, int) (*domain.Todo, error)
	// Get user's Todo List
	GetListByUserId(context.Context, int) ([]*domain.Todo, error)
	// Set a Todo as done
	SetAsDone(context.Context, int) error
}
