package domain

import (
	"context"
	"time"
)

type TodoList struct {
	Id         int64      `json:"id"`
	Title      string     `json:"title"`
	Text       string     `json:"text"`
	CreateTime time.Time  `json:"create_time"`
	Done       bool       `json:"done"`
	DoneTime   *time.Time `json:"done_time"`
}

// This interface should be implemented by infrastructure repository
type TodoListRepository interface {
	// Create new TodoList
	Save(context.Context, *TodoList) error
	// Get a TodoList
	GetOne(context.Context, int64) (*TodoList, error)
	// Get all TodoList
	GetAll(context.Context) ([]*TodoList, error)
	// Set a TodoList as done
	SetAsDone(context.Context, int64) error
}
