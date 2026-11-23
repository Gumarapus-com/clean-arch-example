package repository

import (
	"context"

	"clean_arch_starter/internal/domain"
)

type ApiKeyRepository interface {
	// Create new TodoList
	Create(context.Context, *domain.ApiKey) error

	// Get an ApiKey data by apikey string
	GetOne(context.Context, string) (*domain.ApiKey, error)

	// Set the ApiKey as revoked
	Revoke(context.Context, *domain.ApiKey) error
}
