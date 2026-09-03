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
		Update(ctx context.Context, user *entity.User) error
		GetByID(ctx context.Context, id string) (entity.User, error)
		GetByEmail(ctx context.Context, email string) (entity.User, error)
		List(ctx context.Context, limit, offset uint64, search string, role entity.Role) ([]entity.User, int64, error)
	}

	// SessionRepo defines cache operations for token-session revocation state.
	SessionRepo interface {
		IsBlacklisted(ctx context.Context, sessionID string) (bool, error)
		Blacklist(ctx context.Context, sessionID string, ttl time.Duration) error
		BlacklistOnce(ctx context.Context, sessionID string, ttl time.Duration) (bool, error)
	}
)
