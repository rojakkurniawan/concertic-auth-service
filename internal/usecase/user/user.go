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

const (
	_bearerTokenType  = "Bearer"
	_defaultUserPage  = 1
	_defaultUserLimit = 20
	_maxUserLimit     = 100
)

// UseCase implements user registration, authentication, and retrieval operations.
type UseCase struct {
	repo                 repo.UserRepo
	sessionBlacklistRepo repo.SessionBlacklistRepo
	jwt                  *jwt.Manager
}

// New creates a user use case with its repository and token dependencies.
func New(r repo.UserRepo, sessionBlacklistRepo repo.SessionBlacklistRepo, jwtManager *jwt.Manager) usecase.User {
	return &UseCase{
		repo:                 r,
		sessionBlacklistRepo: sessionBlacklistRepo,
		jwt:                  jwtManager,
	}
}

// Register creates a user with normalized identity fields and a hashed password.
func (uc *UseCase) Register(ctx context.Context, email string, password string) (entity.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.Register: bcrypt.GenerateFromPassword: %w", err)
	}

	now := time.Now().UTC()

	user := entity.User{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: string(hash),
		Role:         entity.RoleUser,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := uc.repo.Store(ctx, &user); err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.Register: uc.repo.Store: %w", err)
	}

	return user, nil
}

// Login validates user credentials and creates a new token pair.
func (uc *UseCase) Login(ctx context.Context, email string, password string) (entity.AuthToken, error) {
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

	sessionID := uuid.New().String()

	accessToken, err := uc.jwt.GenerateAccessToken(user.ID, string(user.Role), sessionID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.jwt.GenerateAccessToken: %w", err)
	}

	refreshToken, err := uc.jwt.GenerateRefreshToken(user.ID, sessionID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Login: uc.jwt.GenerateRefreshToken: %w", err)
	}

	return entity.AuthToken{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        _bearerTokenType,
		ExpiresIn:        int64(uc.jwt.AccessTokenExpiry().Seconds()),
		RefreshExpiresIn: int64(uc.jwt.RefreshTokenExpiry().Seconds()),
	}, nil
}

// Refresh rotates a refresh token and creates a new token pair.
func (uc *UseCase) Refresh(ctx context.Context, rawRefreshToken string) (entity.AuthToken, error) {
	if rawRefreshToken == "" {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	refreshIdentity, err := uc.jwt.ParseRefreshToken(rawRefreshToken)
	if err != nil {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	blacklisted, err := uc.sessionBlacklistRepo.Exists(ctx, refreshIdentity.SessionID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.sessionBlacklistRepo.Exists: %w", err)
	}

	if blacklisted {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	user, err := uc.repo.GetByID(ctx, refreshIdentity.UserID)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return entity.AuthToken{}, entity.ErrInvalidRefreshToken
		}

		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.repo.GetByID: %w", err)
	}

	// A new session ID ensures that a newly generated refresh JWT cannot be
	// identical to the previous token when rotation occurs within the same second.
	sessionID := uuid.New().String()

	accessToken, err := uc.jwt.GenerateAccessToken(user.ID, string(user.Role), sessionID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.jwt.GenerateAccessToken: %w", err)
	}

	refreshToken, err := uc.jwt.GenerateRefreshToken(user.ID, sessionID)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.jwt.GenerateRefreshToken: %w", err)
	}

	refreshTokenTTL := time.Until(refreshIdentity.ExpiresAt)
	if refreshTokenTTL <= 0 {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	stored, err := uc.sessionBlacklistRepo.StoreOnce(ctx, refreshIdentity.SessionID, refreshTokenTTL)
	if err != nil {
		return entity.AuthToken{}, fmt.Errorf("user.UseCase.Refresh: uc.sessionBlacklistRepo.StoreOnce: %w", err)
	}

	if !stored {
		return entity.AuthToken{}, entity.ErrInvalidRefreshToken
	}

	return entity.AuthToken{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        _bearerTokenType,
		ExpiresIn:        int64(uc.jwt.AccessTokenExpiry().Seconds()),
		RefreshExpiresIn: int64(uc.jwt.RefreshTokenExpiry().Seconds()),
	}, nil
}

// Logout blacklists the current token session so its access and refresh tokens cannot be reused.
func (uc *UseCase) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return entity.ErrInvalidAccessToken
	}

	if err := uc.sessionBlacklistRepo.Store(ctx, sessionID, uc.jwt.RefreshTokenExpiry()); err != nil {
		return fmt.Errorf("user.UseCase.Logout: uc.sessionBlacklistRepo.Store: %w", err)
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

// UpdateProfile updates the current user's email.
func (uc *UseCase) UpdateProfile(ctx context.Context, userID, email string) (entity.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if email == "" {
		return entity.User{}, entity.ErrInvalidRequest
	}

	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.UpdateProfile: uc.repo.GetByID: %w", err)
	}

	user.Email = email
	user.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, &user); err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.UpdateProfile: uc.repo.Update: %w", err)
	}

	return user, nil
}

// ChangePassword replaces the current password after verifying the existing one.
func (uc *UseCase) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) error {
	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user.UseCase.ChangePassword: uc.repo.GetByID: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return entity.ErrInvalidCredentials
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("user.UseCase.ChangePassword: bcrypt.GenerateFromPassword: %w", err)
	}

	user.PasswordHash = string(hash)
	user.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, &user); err != nil {
		return fmt.Errorf("user.UseCase.ChangePassword: uc.repo.Update: %w", err)
	}

	return nil
}

// UpdateRole assigns a supported role to the specified user.
func (uc *UseCase) UpdateRole(ctx context.Context, userID, role string) (entity.User, error) {
	assignedRole := entity.Role(strings.TrimSpace(strings.ToLower(role)))
	if !assignedRole.Valid() {
		return entity.User{}, entity.ErrInvalidRequest
	}

	user, err := uc.repo.GetByID(ctx, userID)
	if err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.UpdateRole: uc.repo.GetByID: %w", err)
	}

	user.Role = assignedRole
	user.UpdatedAt = time.Now().UTC()

	if err := uc.repo.Update(ctx, &user); err != nil {
		return entity.User{}, fmt.Errorf("user.UseCase.UpdateRole: uc.repo.Update: %w", err)
	}

	return user, nil
}

// ListUsers returns a paginated list of users for administration.
func (uc *UseCase) ListUsers(ctx context.Context, page, limit int, search, role string) (entity.UserList, error) {
	if page < 1 {
		page = _defaultUserPage
	}

	if limit < 1 {
		limit = _defaultUserLimit
	}

	if limit > _maxUserLimit {
		limit = _maxUserLimit
	}

	search = strings.TrimSpace(search)
	assignedRole := entity.Role(strings.TrimSpace(strings.ToLower(role)))
	if role != "" && !assignedRole.Valid() {
		return entity.UserList{}, entity.ErrInvalidRequest
	}

	offset := uint64((page - 1) * limit)

	users, total, err := uc.repo.List(ctx, uint64(limit), offset, search, assignedRole)
	if err != nil {
		return entity.UserList{}, fmt.Errorf("user.UseCase.ListUsers: uc.repo.List: %w", err)
	}

	return entity.UserList{
		Items: users,
		Page:  page,
		Limit: limit,
		Total: total,
	}, nil
}
