package repository

import (
	"context"

	"clean_arch_starter/internal/domain"
)

type ApiKeyRepository interface {
	Create(context.Context, *domain.ApiKey) error
	// Get one by Apikey string
	GetOne(context.Context, string) (*domain.ApiKey, error)
	// Set the ApiKey as revoked
	Revoke(context.Context, *domain.ApiKey) error
}
