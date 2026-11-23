package driver

import (
	"sync"

	"clean_arch_starter/internal/domain"
)

type MemoryStorage struct {
	Mu     *sync.Mutex
	ApiKey map[int]*domain.ApiKey
	Todo   map[int]*domain.Todo
	User   map[int]*domain.User
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		Mu:     &sync.Mutex{},
		ApiKey: map[int]*domain.ApiKey{},
		Todo:   map[int]*domain.Todo{},
		User:   map[int]*domain.User{},
	}
}
