package repo

import (
	"context"
	"time"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

type (
	// UserRepo defines persistence operations for users.
	UserRepo interface {
		Store(ctx context.Context, user *entity.User) error
		GetByID(ctx context.Context, id string) (entity.User, error)
		GetByEmail(ctx context.Context, email string) (entity.User, error)
	}

	// RefreshTokenRepo defines persistence operations for refresh token sessions.
	RefreshTokenRepo interface {
		Store(ctx context.Context, refreshToken *entity.RefreshToken) error
		Rotate(ctx context.Context, tokenHash string, replacementID string, replacementHash string, rotatedAt time.Time) (entity.RefreshToken, error)
		RevokeFamily(ctx context.Context, tokenHash string, revokedAt time.Time) error
	}
)
