package memory

import (
	"clean_arch_starter/driver"
	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/repository"
	"context"
)

type userRepository struct {
	storage *driver.MemoryStorage
}

func NewUserRepository(storage *driver.MemoryStorage) *userRepository {
	return &userRepository{storage: storage}
}

type UserRepository interface {
	Create(context.Context, *domain.User) error
	GetById(context.Context, int) (*domain.User, error)
	GetByEmail(context.Context, string) (*domain.User, error)
	GetAll(context.Context) ([]*domain.User, error)
}

func (repo *userRepository) Create(ctx context.Context, user *domain.User) error {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	// mapIds := slices.Collect(maps.Keys(repo.storage.User))
	// if len(mapIds) == 0 {
	// 	lastId = 0
	// } else {
	// 	slices.Sort(mapIds)
	// 	lastId = mapIds[len(mapIds)-1]
	// }

	lastId := 0
	for id, u := range repo.storage.User {
		if u.Email == user.Email {
			return repository.ErrDuplicateData
		}
		lastId = id
	}

	repo.storage.User[lastId+1] = user

	return nil
}

func (repo *userRepository) GetById(ctx context.Context, userId int) (*domain.User, error) {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	for _, user := range repo.storage.User {
		if user.Id == userId {
			return user, nil
		}
	}

	return nil, domain.ErrNotFound
}

func (repo *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	for _, user := range repo.storage.User {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, domain.ErrNotFound
}
