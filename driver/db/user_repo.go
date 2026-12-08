package db

import (
	"context"
	"database/sql"
	"fmt"

	"clean_arch_starter/internal/domain"
)

// Must implement internal/domain/user.go:UserRepository
type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *userRepository {
	return &userRepository{db: db}
}

func (repo *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := "INSERT INTO user (email, password, fullname) VALUES (?, ?, ?)"
	result, err := repo.db.Exec(query, user.Email, user.Password, user.FullName)
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	resultId, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	user.Id = int(resultId)
	return nil
}

func (repo *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	rows := repo.db.QueryRow(
		"SELECT id, email, password, fullname FROM user WHERE email = ? LIMIT 1",
		email,
	)

	user := &domain.User{}
	if err := rows.Scan(&user.Id, &user.Email, &user.Password, &user.FullName); err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		} else {
			return nil, err
		}
	}

	return user, nil
}

func (repo *userRepository) GetById(ctx context.Context, id int) (*domain.User, error) {
	rows := repo.db.QueryRow(
		"SELECT id, email, password, fullname FROM user WHERE id = ? LIMIT 1",
		id,
	)

	user := &domain.User{}
	if err := rows.Scan(&user.Id, &user.Email, &user.Password, &user.FullName); err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		} else {
			return nil, err
		}
	}

	return user, nil
}

func (repo *userRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	users := []*domain.User{}

	rows, err := repo.db.Query("SELECT id, email, password, fullname FROM user")
	if err != nil {
		return users, err
	}
	defer rows.Close()

	for rows.Next() {
		user := &domain.User{}
		err := rows.Scan(&user.Id, &user.Email, &user.Password, &user.FullName)
		if err != nil {
			return users, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return users, err
	}
	return users, nil
}
