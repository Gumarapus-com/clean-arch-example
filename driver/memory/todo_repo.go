package memory

import (
	"context"
	"maps"
	"slices"
	"time"

	"clean_arch_starter/driver"
	"clean_arch_starter/internal/domain"
)

// Must implement internal/domain/user.go:TodoRepository
type todoListRepository struct {
	storage *driver.MemoryStorage
}

func NewTodoListRepository(storage *driver.MemoryStorage) *todoListRepository {
	return &todoListRepository{storage: storage}
}

func (repo *todoListRepository) Create(ctx context.Context, todo *domain.Todo) error {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	var lastId int
	mapIds := slices.Collect(maps.Keys(repo.storage.Todo))
	if len(mapIds) == 0 {
		lastId = 0
	} else {
		slices.Sort(mapIds)
		lastId = mapIds[len(mapIds)-1]
	}

	todo.Id = lastId + 1
	repo.storage.Todo[todo.Id] = todo

	return nil
}

func (repo *todoListRepository) GetOne(ctx context.Context, todoId int) (*domain.Todo, error) {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	for _, todo := range repo.storage.Todo {
		if todo.Id == todoId {
			return todo, nil
		}
	}

	return nil, domain.ErrNotFound
}

func (repo *todoListRepository) GetListByUserId(ctx context.Context, userId int) ([]*domain.Todo, error) {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	todoList := []*domain.Todo{}

	for _, todo := range repo.storage.Todo {
		if todo.UserID == userId {
			todoList = append(todoList, todo)
		}
	}

	return todoList, nil
}

func (repo *todoListRepository) SetAsDone(ctx context.Context, todoId int) error {
	repo.storage.Mu.Lock()
	defer repo.storage.Mu.Unlock()

	for _, todo := range repo.storage.Todo {
		if todo.Id == todoId {
			if todo.Done {
				return domain.ErrTodoAlreadyDone
			}
			todo.Done = true
			now := time.Now()
			todo.DoneTime = &now
			return nil
		}
	}

	return domain.ErrNotFound
}
