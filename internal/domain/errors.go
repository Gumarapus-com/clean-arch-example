package domain

import "errors"

var (
	// Commin errors
	ErrInternalServer     = errors.New("internal server error")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrNotFound           = errors.New("not found")

	// Apikey
	ErrAuthenticationFailed = errors.New("authentication failed")

	// Todo
	ErrTodoAlreadyDone = errors.New("todo task has already been done")

	// User
	ErrDuplicateEmail = errors.New("duplicate email error")
)
