// Package usecase defines contracts for application business logic.
package usecase

import (
	"context"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

type (
	// User defines business operations for registration, authentication, and user retrieval.
	User interface {
		Register(ctx context.Context, email, fullName, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (entity.AuthToken, error)
		Refresh(ctx context.Context, refreshToken string) (entity.AuthToken, error)
		Logout(ctx context.Context, sessionID string) error
		GetUser(ctx context.Context, userID string) (entity.User, error)
		UpdateProfile(ctx context.Context, userID, email, fullName string) (entity.User, error)
		ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error
		UpdateRole(ctx context.Context, userID, role string) (entity.User, error)
		ListUsers(ctx context.Context, page, limit int, search, role string) (entity.UserList, error)
	}
)
