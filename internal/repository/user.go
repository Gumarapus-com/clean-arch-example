package repository

import (
	"clean_arch_starter/internal/domain"
	"context"
)

type UserRepository interface {
	Create(context.Context, *domain.User) error
	GetById(context.Context, int) (*domain.User, error)
	GetByEmail(context.Context, string) (*domain.User, error)
}
