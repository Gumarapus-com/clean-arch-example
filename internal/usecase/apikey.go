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
	// Authenticate using apikey
	Authenticate(context.Context, string) (*domain.ApiKey, error)
	// Generate apikey by user's email and password
	Create(context.Context, int) (*domain.ApiKey, error)
	// Revoke an apikey
	Revoke(context.Context, *domain.ApiKey) error
}

type apikeyService struct {
	repo     repository.ApiKeyRepository
	userRepo repository.UserRepository
}

func NewApikeyService(
	ctx context.Context,
	repo repository.ApiKeyRepository,
	userRepo repository.UserRepository,
) *apikeyService {
	return &apikeyService{repo: repo, userRepo: userRepo}
}

func (srv *apikeyService) Authenticate(ctx context.Context, apikeyStr string) (*domain.ApiKey, error) {
	apikey, err := srv.repo.GetOne(ctx, apikeyStr)
	if err != nil {
		return nil, ErrAuthenticationFailed
	}
	if apikey == nil {
		return nil, ErrAuthenticationFailed
	}
	return apikey, nil
}

func (srv *apikeyService) Create(ctx context.Context, userId int) (*domain.ApiKey, error) {
	apikey := domain.NewApiKey(userId)
	if err := srv.repo.Create(ctx, apikey); err != nil {
		return nil, domain.ErrInternalServer
	}

	return apikey, nil
}

func (srv *apikeyService) Revoke(ctx context.Context, apikey *domain.ApiKey) error {
	if err := srv.repo.Revoke(ctx, apikey); err != nil {
		return domain.ErrInternalServer
	}
	return nil
}
