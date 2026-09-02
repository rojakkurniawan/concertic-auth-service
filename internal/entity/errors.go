package entity

import "errors"

var (
	// ErrUserNotFound indicates that the requested user does not exist.
	ErrUserNotFound = errors.New("user not found")

	// ErrUserAlreadyExists indicates that the username or email is already registered.
	ErrUserAlreadyExists = errors.New("user already exists")

	// ErrInvalidCredentials indicates that the supplied login credentials are invalid.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInvalidAccessToken indicates that an access token is invalid or expired.
	ErrInvalidAccessToken = errors.New("invalid access token")

	// ErrInvalidRefreshToken indicates that a refresh token is invalid, expired, or revoked.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)
