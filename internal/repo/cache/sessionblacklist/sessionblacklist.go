package sessionblacklist

import (
	"context"
	"fmt"
	"time"

	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/redis"
)

const _keyPrefix = "auth:blacklist:session:"

// Repo implements session blacklist caching using Redis.
type Repo struct {
	*redis.Redis
}

// New creates a session blacklist repository backed by Redis.
func New(r *redis.Redis) repo.SessionBlacklistRepo {
	return &Repo{r}
}

// Exists reports whether a token session has been blacklisted.
func (r *Repo) Exists(ctx context.Context, sessionID string) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("sessionblacklist.Repo.Exists: session ID must not be empty")
	}

	exists, err := r.Client.Exists(ctx, _keyPrefix+sessionID).Result()
	if err != nil {
		return false, fmt.Errorf("sessionblacklist.Repo.Exists: r.Client.Exists: %w", err)
	}

	return exists == 1, nil
}

// Store blacklists a token session for the supplied TTL.
func (r *Repo) Store(ctx context.Context, sessionID string, ttl time.Duration) error {
	if sessionID == "" {
		return fmt.Errorf("sessionblacklist.Repo.Store: session ID must not be empty")
	}

	if ttl <= 0 {
		return fmt.Errorf("sessionblacklist.Repo.Store: TTL must be greater than zero")
	}

	err := r.Client.Set(ctx, _keyPrefix+sessionID, "1", ttl).Err()
	if err != nil {
		return fmt.Errorf("sessionblacklist.Repo.Store: r.Client.Set: %w", err)
	}

	return nil
}

// StoreOnce blacklists a token session only when it has not been stored before.
func (r *Repo) StoreOnce(ctx context.Context, sessionID string, ttl time.Duration) (bool, error) {
	if sessionID == "" {
		return false, fmt.Errorf("sessionblacklist.Repo.StoreOnce: session ID must not be empty")
	}

	if ttl <= 0 {
		return false, fmt.Errorf("sessionblacklist.Repo.StoreOnce: TTL must be greater than zero")
	}

	stored, err := r.Client.SetNX(ctx, _keyPrefix+sessionID, "1", ttl).Result()
	if err != nil {
		return false, fmt.Errorf("sessionblacklist.Repo.StoreOnce: r.Client.SetNX: %w", err)
	}

	return stored, nil
}
