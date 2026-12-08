package repository

import (
	"context"

	"clean_arch_starter/internal/domain"
)

type UserRepository interface {
	// Create new User
	Create(context.Context, *domain.User) error
	// Get a single user by Id
	GetById(context.Context, int) (*domain.User, error)
	// Get a single user by the email
	GetByEmail(context.Context, string) (*domain.User, error)
}
