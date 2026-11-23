package usecase

import (
	"context"
	"time"

	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/repository"
)

type CreateTodoInput struct {
	Title  string `json:"title"`
	Text   string `json:"text"`
	UserID int    `json:"user_id"`
}

type TodoService interface {
	Create(context.Context, CreateTodoInput) (*domain.Todo, error)
	Get(context.Context, int) (*domain.Todo, error)
	GetByUserId(context.Context, int) ([]*domain.Todo, error)
	SetAsDone(context.Context, int) error
}

type todoService struct {
	repo repository.TodoListRepository
}

func NewTodoService(ctx context.Context, repo repository.TodoListRepository) *todoService {
	return &todoService{repo: repo}
}

func (srv *todoService) Create(ctx context.Context, input CreateTodoInput) (*domain.Todo, error) {
	todo := domain.Todo{
		Title:      input.Title,
		Text:       input.Text,
		CreateTime: time.Now(),
		UserID:     input.UserID,
	}
	err := srv.repo.Create(ctx, &todo)
	if err != nil {
		return nil, err
	}
	return &todo, err
}

func (srv *todoService) Get(ctx context.Context, todoId int) (*domain.Todo, error) {
	todo, err := srv.repo.GetOne(ctx, todoId)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (srv *todoService) GetByUserId(ctx context.Context, userId int) ([]*domain.Todo, error) {
	todos, err := srv.repo.GetListByUserId(ctx, userId)
	if err != nil {
		return []*domain.Todo{}, err
	}
	return todos, nil
}

func (srv *todoService) SetAsDone(ctx context.Context, todoListId int) error {
	return srv.repo.SetAsDone(ctx, todoListId)
}
