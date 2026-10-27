package domain

import "context"

type User struct {
	Id       int64
	Email    string `json:"email"`
	Password string `json:"-"`
	FullName string `json:"fullname"`
}

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
	// GetOne(ctx context.Context, email string) ([]*User, error)
	Save(ctx context.Context, user *User) error
}
