package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"clean_arch_starter/pkg/domain"
)

// Must implement internal/domain/todo.go:TodoListRepository
type todoListRepository struct {
	db *sql.DB
}

func NewTodoListRepository(db *sql.DB) *todoListRepository {
	return &todoListRepository{db: db}
}

func (repo *todoListRepository) Save(ctx context.Context, todo *domain.TodoList) error {
	result, err := repo.db.Exec("INSERT INTO todo_list (title, text) VALUES (?, ?)", todo.Title, todo.Text)
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	resultId, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}

	todo.Id = resultId
	return nil
}

func (repo *todoListRepository) GetOne(ctx context.Context, todoId int64) (*domain.TodoList, error) {
	rows := repo.db.QueryRow("SELECT * FROM todo_list WHERE id=? LIMIT 1", todoId)
	// if err != nil {
	// 	return nil, fmt.Errorf("DB transaction error: %w", err)
	// }
	todo := domain.TodoList{}
	err := rows.Scan(
		&todo.Id,
		&todo.Title,
		&todo.Text,
		&todo.CreateTime,
		&todo.Done,
		&todo.DoneTime,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("Not found")
		} else {
			return nil, err
		}
	}

	return &todo, nil
}

func (repo *todoListRepository) GetAll(ctx context.Context) ([]*domain.TodoList, error) {
	result := []*domain.TodoList{}

	// rows, err := repo.db.Query("SELECT title, text, create_time, done, done_time FROM todo_list")
	rows, err := repo.db.Query("SELECT * FROM todo_list")
	if err != nil {
		return result, fmt.Errorf("DB transaction error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		todo := &domain.TodoList{}
		err := rows.Scan(
			&todo.Id,
			&todo.Title,
			&todo.Text,
			&todo.CreateTime,
			&todo.Done,
			&todo.DoneTime,
		)
		if err != nil {
			return result, err
		}
		result = append(result, todo)
	}
	return result, nil
}

func (repo *todoListRepository) SetAsDone(ctx context.Context, todoId int64) error {
	_, err := repo.db.Exec(
		"UPDATE todo_list SET done = 1, done_time = ? WHERE id = ?",
		time.Now(),
		todoId,
	)
	if err != nil {
		return fmt.Errorf("DB transaction error: %w", err)
	}
	return nil
}
