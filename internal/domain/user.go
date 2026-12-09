package domain

import (
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Id       int    `json:"-"`
	Email    string `json:"email"`
	Password string `json:"-"`
	FullName string `json:"fullname"`
}

// Check input password againts stored hashed password
func (u *User) CheckPassword(password string) bool {
	if u.Password == "" || password == "" {
		return false
	} else if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return false
	}
	return true
}
