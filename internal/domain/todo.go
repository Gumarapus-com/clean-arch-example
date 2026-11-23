package domain

import (
	"time"
)

type Todo struct {
	Id         int        `json:"id"`
	Title      string     `json:"title"`
	Text       string     `json:"text"`
	CreateTime time.Time  `json:"create_time"`
	Done       bool       `json:"done"`
	DoneTime   *time.Time `json:"done_time"`
	UserID     int        `json:"user_id"`
}
