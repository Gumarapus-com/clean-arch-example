package usecase

import (
	"context"

	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/repository"
)

// Login is used to create ApiKey
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ApiKeyService interface {
	// Generate apikey by user's email and password
	Create(context.Context, int) (*domain.ApiKey, error)
	// Authenticate using apikey
	Authenticate(context.Context, string) (*domain.ApiKey, error)
	// Revoke an apikey
	Revoke(context.Context, *domain.ApiKey) error
}

type apikeyService struct {
	repo     repository.ApiKeyRepository
	userRepo repository.UserRepository
}

func NewApikeyService(
	repo repository.ApiKeyRepository,
	userRepo repository.UserRepository,
) *apikeyService {
	return &apikeyService{repo: repo, userRepo: userRepo}
}

// Generate apikey for the user
func (srv *apikeyService) Create(ctx context.Context, userId int) (*domain.ApiKey, error) {
	apikey := domain.NewApiKey(userId)
	if err := srv.repo.Create(ctx, apikey); err != nil {
		return nil, domain.ErrInternalServer
	}

	return apikey, nil
}

// Get and validate the apikey
func (srv *apikeyService) Authenticate(ctx context.Context, apikeyStr string) (*domain.ApiKey, error) {
	apikey, err := srv.repo.GetOne(ctx, apikeyStr)
	if err != nil {
		return nil, domain.ErrAuthenticationFailed
	}
	if apikey == nil {
		return nil, domain.ErrAuthenticationFailed
	}
	return apikey, nil
}

// Set the apikey as revoked
func (srv *apikeyService) Revoke(ctx context.Context, apikey *domain.ApiKey) error {
	if err := srv.repo.Revoke(ctx, apikey); err != nil {
		return domain.ErrInternalServer
	}
	return nil
}
