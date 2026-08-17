package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
	"github.com/rojakkurniawan/concertic-auth-service/internal/repo"
	"github.com/rojakkurniawan/concertic-auth-service/internal/usecase"
	"github.com/rojakkurniawan/concertic-auth-service/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

// UseCase implements user registration, authentication, and retrieval operations.
type UseCase struct {
	repo repo.UserRepo
	jwt  *jwt.Manager
}

// New creates a user use case with its repository and token manager dependencies.
func New(r repo.UserRepo, j *jwt.Manager) usecase.User {
	return &UseCase{
		repo: r,
		jwt:  j,
	}
}

// Register creates a user with normalized identity fields and a hashed password.
func (uc *UseCase) Register(ctx context.Context, username, email, password string) (entity.User, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.Register: bcrypt.GenerateFromPassword: %w", err)
	}

	now := time.Now().UTC()

	user := entity.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err = uc.repo.Store(ctx, &user)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.Register: uc.repo.Store: %w", err)
	}

	return user, nil
}

// Login validates user credentials and returns a new authentication token.
func (uc *UseCase) Login(ctx context.Context, email, password string) (entity.AuthToken, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return entity.AuthToken{}, entity.ErrInvalidCredentials
		}

		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.repo.GetByEmail: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return entity.AuthToken{}, entity.ErrInvalidCredentials
	}

	token, err := uc.jwt.GenerateToken(user.ID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.jwt.GenerateToken: %w", err)
	}

	return entity.AuthToken{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(uc.jwt.TokenExpiry().Seconds()),
	}, nil
}

// GetUser returns a user by ID.
func (uc *UseCase) GetUser(ctx context.Context, userID string) (entity.User, error) {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.GetUser: uc.repo.GetByID: %w", err)
	}

	return user, nil
}
