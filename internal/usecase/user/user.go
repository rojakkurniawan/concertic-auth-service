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
	"github.com/rojakkurniawan/concertic-auth-service/pkg/token"
	"golang.org/x/crypto/bcrypt"
)

const _bearerTokenType = "Bearer"

// UseCase implements user registration, authentication, and retrieval operations.
type UseCase struct {
	repo               repo.UserRepo
	refreshRepo        repo.RefreshTokenRepo
	jwt                *jwt.Manager
	refreshTokenExpiry time.Duration
}

// New creates a user use case with its repository and token dependencies.
func New(r repo.UserRepo, refreshRepo repo.RefreshTokenRepo, jwtManager *jwt.Manager, refreshTokenExpiry time.Duration) usecase.User {
	return &UseCase{
		repo:               r,
		refreshRepo:        refreshRepo,
		jwt:                jwtManager,
		refreshTokenExpiry: refreshTokenExpiry,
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
		Role:         entity.RoleUser,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err = uc.repo.Store(ctx, &user)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.Register: uc.repo.Store: %w", err)
	}

	return user, nil
}

// Login validates user credentials and creates a new token session.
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

	accessToken, err := uc.jwt.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.jwt.GenerateToken: %w", err)
	}

	rawRefreshToken, err := token.Generate()
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: token.Generate: %w", err)
	}

	now := time.Now().UTC()
	refreshExpiresAt := now.Add(uc.refreshTokenExpiry)

	refreshToken := entity.RefreshToken{
		ID:        uuid.New().String(),
		FamilyID:  uuid.New().String(),
		UserID:    user.ID,
		TokenHash: token.Hash(rawRefreshToken),
		ExpiresAt: refreshExpiresAt,
		CreatedAt: now,
	}

	if err := uc.refreshRepo.Store(ctx, &refreshToken); err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.refreshRepo.Store: %w", err)
	}

	return entity.AuthToken{
		AccessToken:      accessToken,
		RefreshToken:     rawRefreshToken,
		TokenType:        _bearerTokenType,
		ExpiresIn:        int64(uc.jwt.TokenExpiry().Seconds()),
		RefreshExpiresIn: int64(uc.refreshTokenExpiry.Seconds()),
	}, nil
}

// Refresh rotates a refresh token and creates a new access token.
func (uc *UseCase) Refresh(ctx context.Context, rawRefreshToken string) (entity.AuthToken, error) {
	if rawRefreshToken == "" {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	replacementToken, err := token.Generate()
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: token.Generate: %w", err)
	}

	now := time.Now().UTC()

	current, err := uc.refreshRepo.Rotate(
		ctx,
		token.Hash(rawRefreshToken),
		uuid.New().String(),
		token.Hash(replacementToken),
		now,
	)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRefreshToken) ||
			errors.Is(err, entity.ErrRefreshTokenReused) {
			return entity.AuthToken{}, entity.ErrInvalidRefreshToken
		}

		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.refreshRepo.Rotate: %w", err)
	}

	user, err := uc.repo.GetByID(ctx, current.UserID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.repo.GetByID: %w", err)
	}

	accessToken, err := uc.jwt.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.jwt.GenerateToken: %w", err)
	}

	return entity.AuthToken{
		AccessToken:      accessToken,
		RefreshToken:     replacementToken,
		TokenType:        _bearerTokenType,
		ExpiresIn:        int64(uc.jwt.TokenExpiry().Seconds()),
		RefreshExpiresIn: int64(current.ExpiresAt.Sub(now).Seconds()),
	}, nil
}

// Logout revokes the session family associated with a refresh token.
func (uc *UseCase) Logout(ctx context.Context, rawRefreshToken string) error {
	if rawRefreshToken == "" {
		return entity.ErrInvalidRefreshToken
	}

	err := uc.refreshRepo.RevokeFamily(
		ctx,
		token.Hash(rawRefreshToken),
		time.Now().UTC(),
	)
	if err != nil {
		if errors.Is(err, entity.ErrInvalidRefreshToken) {
			return entity.ErrInvalidRefreshToken
		}

		return fmt.Errorf("user.UseCase.Logout: uc.refreshRepo.RevokeFamily: %w", err)
	}

	return nil
}

// GetUser returns a user by ID.
func (uc *UseCase) GetUser(ctx context.Context, userID string) (entity.User, error) {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.GetUser: uc.repo.GetByID: %w", err)
	}

	return user, nil
}
