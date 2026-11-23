package usecase

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"clean_arch_starter/internal/domain"
	"clean_arch_starter/internal/repository"
)

type CreateUserInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"fullname"`
}

type UserService interface {
	CreateUser(context.Context, CreateUserInput) (*domain.User, error)
	GetUserById(context.Context, int) (*domain.User, error)
	GetUserByEmail(context.Context, string) (*domain.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(ctx context.Context, repo repository.UserRepository) *userService {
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
	err = srv.repo.Create(ctx, &user)
	return &user, err
}

func (srv *userService) GetUserById(ctx context.Context, userId int) (*domain.User, error) {
	user, err := srv.repo.GetById(ctx, userId)
	return user, err
}

func (srv *userService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := srv.repo.GetByEmail(ctx, email)
	return user, err
}
