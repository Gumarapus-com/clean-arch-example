package domain

import "errors"

var (
	ErrInternalServer     = errors.New("Internal server error")
	ErrInvalidCredentials = errors.New("Invalid credentials")
	ErrNotFound           = errors.New("Not found")
)
