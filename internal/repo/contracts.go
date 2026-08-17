package repo

import (
	"context"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

type (
	// UserRepo defines persistence operations for users.
	UserRepo interface {
		Store(ctx context.Context, user *entity.User) error
		GetByID(ctx context.Context, id string) (entity.User, error)
		GetByEmail(ctx context.Context, email string) (entity.User, error)
	}
)
