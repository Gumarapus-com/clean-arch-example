package usecase

import (
	"context"
	"time"

	"clean_arch_starter/pkg/domain"
)

type CreateTodoInput struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type TodoListService interface {
	Create(ctx context.Context, input CreateTodoInput) (*domain.TodoList, error)
	Get(ctx context.Context, todoId int64) (*domain.TodoList, error)
	GetAll(ctx context.Context) ([]*domain.TodoList, error)
	// TODO
	SetAsDone(ctx context.Context, todoListId int64) error
}

type todoListService struct {
	repo domain.TodoListRepository
}

func NewTodoListService(ctx context.Context, repo domain.TodoListRepository) *todoListService {
	return &todoListService{repo: repo}
}

func (srv *todoListService) Create(ctx context.Context, input CreateTodoInput) (*domain.TodoList, error) {
	todo := domain.TodoList{
		Title:      input.Title,
		Text:       input.Text,
		CreateTime: time.Now(),
	}
	err := srv.repo.Save(ctx, &todo)
	if err != nil {
		return nil, err
	}
	return &todo, err
}

func (srv *todoListService) Get(ctx context.Context, todoId int64) (*domain.TodoList, error) {
	todo, err := srv.repo.GetOne(ctx, todoId)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (srv *todoListService) GetAll(ctx context.Context) ([]*domain.TodoList, error) {
	todos, err := srv.repo.GetAll(ctx)
	if err != nil {
		return []*domain.TodoList{}, err
	}
	return todos, nil
}

func (srv *todoListService) SetAsDone(ctx context.Context, todoListId int64) error {
	return srv.repo.SetAsDone(ctx, todoListId)
}
