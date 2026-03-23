package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

type User struct {
	ID           string
	Email        string
	Role         string
	PasswordHash string
	CreatedAt    time.Time
}

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

func NewUser(ID, email, role, passwordHash string, createdAt time.Time) (User, error) {
	if !isValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if role != RoleAdmin && role != RoleUser {
		return User{}, ErrInvalidRole
	}
	return User{ID: ID, Email: email, Role: role, PasswordHash: passwordHash, CreatedAt: createdAt}, nil
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidRole        = errors.New("invalid role")
	ErrNotAllowed         = errors.New("not allowed")
)

func isValidEmail(email string) bool {
	email = strings.TrimSpace(email)

	if email == "" {
		return false
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	return addr.Address == email
}
