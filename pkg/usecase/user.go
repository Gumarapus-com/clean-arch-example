package usecase

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"clean_arch_starter/pkg/domain"
)

type CreateUserInput struct {
	Email    string
	Password string
	FullName string
}

type UserService interface {
	CreateUser(context.Context, CreateUserInput) (*domain.User, error)
	GetUserByEmail(context.Context, string) (*domain.User, error)
	GetAllUser(context.Context) ([]*domain.User, error)
}

type userService struct {
	repo domain.UserRepository
}

func NewUserService(ctx context.Context, repo domain.UserRepository) *userService {
	return &userService{repo: repo}
}

func (srv *userService) CreateUser(ctx context.Context, input CreateUserInput) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := domain.User{
		Email:    input.Email,
		Password: string(hash),
		FullName: input.FullName,
	}
	err = srv.repo.Save(ctx, &user)
	return &user, err
}

func (srv *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := srv.repo.GetByEmail(ctx, email)
	return user, err
}

func (srv *userService) GetAllUser(ctx context.Context) ([]*domain.User, error) {
	users, err := srv.repo.GetAll(ctx)
	return users, err
}
