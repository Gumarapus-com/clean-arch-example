package memory

import (
	"context"
	"maps"
	"slices"
	"time"

	"clean_arch_starter/driver"
	"clean_arch_starter/internal/domain"
)

// Must implement internal/domain/user.go:ApiKeyRepository
type apikeyRepository struct {
	storage *driver.MemoryStorage
}

func NewApiKeyRepository(storage *driver.MemoryStorage) *apikeyRepository {
	return &apikeyRepository{storage: storage}
}

func (repo *apikeyRepository) Create(ctx context.Context, apikey *domain.ApiKey) error {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	var lastId int
	apikeyIds := slices.Collect(maps.Keys(repo.storage.ApiKey))
	if len(apikeyIds) == 0 {
		lastId = 0
	} else {
		slices.Sort(apikeyIds)
		lastId = apikeyIds[len(apikeyIds)-1]
	}

	apikey.Id = lastId + 1
	repo.storage.ApiKey[apikey.Id] = apikey

	return nil
}

func (repo *apikeyRepository) GetOne(ctx context.Context, apikeySrt string) (*domain.ApiKey, error) {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	for _, apikey := range repo.storage.ApiKey {
		if apikey.Apikey == apikeySrt {
			return apikey, nil
		}
	}

	return nil, domain.ErrNotFound
}

func (repo *apikeyRepository) Revoke(ctx context.Context, apikey *domain.ApiKey) error {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	var selectedApiKey *domain.ApiKey

	for _, item := range repo.storage.ApiKey {
		if apikey.Id == item.Id {
			selectedApiKey = apikey
		}
	}

	if selectedApiKey == nil {
		return domain.ErrNotFound
	}

	apikey.IsRevoked = true
	now := time.Now()
	apikey.RevokeTime = &now

	return nil
}
