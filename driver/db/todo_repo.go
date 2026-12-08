package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"clean_arch_starter/internal/domain"
)

// Must implement internal/domain/user.go:TodoRepository
type todoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *todoRepository {
	return &todoRepository{db: db}
}

func (repo *todoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	result, err := repo.db.Exec("INSERT INTO todo_list (title, text, user_id) VALUES (?, ?, ?)", todo.Title, todo.Text, todo.UserID)
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	resultId, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	todo.Id = int(resultId)
	return nil
}

func (repo *todoRepository) GetOne(ctx context.Context, todoId int) (*domain.Todo, error) {
	rows := repo.db.QueryRow("SELECT * FROM todo_list WHERE id=? LIMIT 1", todoId)

	todo := domain.Todo{}
	err := rows.Scan(
		&todo.Id,
		&todo.Title,
		&todo.Text,
		&todo.CreateTime,
		&todo.Done,
		&todo.DoneTime,
		&todo.UserID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		} else {
			return nil, err
		}
	}

	return &todo, nil
}

func (repo *todoRepository) GetListByUserId(ctx context.Context, userId int) ([]*domain.Todo, error) {
	result := []*domain.Todo{}

	// rows, err := repo.db.Query("SELECT title, text, create_time, done, done_time FROM todo_list")
	rows, err := repo.db.Query("SELECT * FROM todo_list WHERE user_id = ?", userId)
	if err != nil {
		return result, fmt.Errorf("DB transaction error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		todo := &domain.Todo{}
		err := rows.Scan(
			&todo.Id,
			&todo.Title,
			&todo.Text,
			&todo.CreateTime,
			&todo.Done,
			&todo.DoneTime,
			&todo.UserID,
		)
		if err != nil {
			return result, err
		}
		result = append(result, todo)
	}
	return result, nil
}

func (repo *todoRepository) SetAsDone(ctx context.Context, todoId int) error {
	result, err := repo.db.Exec(
		"UPDATE todo_list SET done = 1, done_time = ? WHERE id = ?",
		time.Now(),
		todoId,
	)
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	n, err := result.RowsAffected()
	if err != nil {
		if errors.Is(sql.ErrNoRows, err) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
