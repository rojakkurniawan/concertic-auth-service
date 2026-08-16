// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"context"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

type (
	// User
	User interface {
		Register(ctx context.Context, username, email, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (entity.AuthToken, error)
		GetUser(ctx context.Context, userID string) (entity.User, error)
	}
)
