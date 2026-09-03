package session

import (
	"context"
	"fmt"
	"time"

	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/redis"
)

const _keyPrefix = "auth:blacklist:session:"

// Repo implements session revocation caching using Redis.
type Repo struct {
	*redis.Redis
}

// New creates a session repository backed by Redis.
func New(r *redis.Redis) repo.SessionRepo {
	return &Repo{r}
}

// IsBlacklisted reports whether a token session has been blacklisted.
func (r *Repo) IsBlacklisted(ctx context.Context, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session.Repo.IsBlacklisted: session ID must not be empty")
	}

	exists, err := r.Client.Exists(ctx, _keyPrefix+sessionID).Result()
	if err != nil {
		return false, fmt.Errorf("session.Repo.IsBlacklisted: r.Client.Exists: %w", err)
	}

	return exists == 1, nil
}

// Blacklist marks a token session as revoked for the supplied TTL.
func (r *Repo) Blacklist(ctx context.Context, sessionID string, ttl time.Duration) error {
	if sessionID == "" {
		return fmt.Errorf("session.Repo.Blacklist: session ID must not be empty")
	}

	if ttl <= 0 {
		return fmt.Errorf("session.Repo.Blacklist: TTL must be greater than zero")
	}

	err := r.Client.Set(ctx, _keyPrefix+sessionID, "1", ttl).Err()
	if err != nil {
		return fmt.Errorf("session.Repo.Blacklist: r.Client.Set: %w", err)
	}

	return nil
}

// BlacklistOnce blacklists a token session only when it has not been blacklisted before.
func (r *Repo) BlacklistOnce(ctx context.Context, sessionID string, ttl time.Duration) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("session.Repo.BlacklistOnce: session ID must not be empty")
	}

	if ttl <= 0 {
		return false, fmt.Errorf("session.Repo.BlacklistOnce: TTL must be greater than zero")
	}

	stored, err := r.Client.SetNX(ctx, _keyPrefix+sessionID, "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("session.Repo.BlacklistOnce: r.Client.SetNX: %w", err)
	}

	return stored, nil
}
