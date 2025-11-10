package models

import "errors"

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidUserData = errors.New("invalid user data")
	ErrEmailRequired   = errors.New("email is required")
	ErrNameRequired    = errors.New("name is required")
)

