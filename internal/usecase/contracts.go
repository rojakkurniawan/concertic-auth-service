// Package usecase defines contracts for application business logic.
package usecase

import (
	"context"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

type (
	// User defines business operations for registration, authentication, and user retrieval.
	User interface {
		Register(ctx context.Context, username, email, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (entity.AuthToken, error)
		Refresh(ctx context.Context, refreshToken string) (entity.AuthToken, error)
		Logout(ctx context.Context, refreshToken string) error
		GetUser(ctx context.Context, userID string) (entity.User, error)
	}
)
