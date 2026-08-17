package entity

import "errors"

var (
	// ErrUserNotFound indicates that the requested user does not exist.
	ErrUserNotFound = errors.New("user not found")

	// ErrUserAlreadyExists indicates that the username or email is already registered.
	ErrUserAlreadyExists = errors.New("user already exists")

	// ErrInvalidCredentials indicates that the supplied login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")
)
