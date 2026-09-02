package jwt

import (
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

const (
	_minimumSecretLength = 32

	_accessTokenType  = "access"
	_refreshTokenType = "refresh"
)

// Manager generates and validates JWT authentication tokens.
type Manager struct {
	secret             []byte
	accessTokenExpiry  time.Duration
	refreshTokenExpiry time.Duration
}

// New creates a JWT manager using an HMAC secret.
func New(secret string, accessTokenExpiry time.Duration, refreshTokenExpiry time.Duration) (*Manager, error) {
	if len(secret) < _minimumSecretLength {
		return nil, fmt.Errorf("jwt.New: secret must be at least %d characters", _minimumSecretLength)
	}

	if accessTokenExpiry <= 0 {
		return nil, fmt.Errorf("jwt.New: access token expiry must be greater than zero")
	}

	if refreshTokenExpiry <= 0 {
		return nil, fmt.Errorf("jwt.New: refresh token expiry must be greater than zero")
	}

	return &Manager{
		secret:             []byte(secret),
		accessTokenExpiry:  accessTokenExpiry,
		refreshTokenExpiry: refreshTokenExpiry,
	}, nil
}

// AccessTokenExpiry returns the configured access-token lifetime.
func (m *Manager) AccessTokenExpiry() time.Duration {
	return m.accessTokenExpiry
}

// RefreshTokenExpiry returns the configured refresh-token lifetime.
func (m *Manager) RefreshTokenExpiry() time.Duration {
	return m.refreshTokenExpiry
}

// GenerateAccessToken creates a signed JWT access token.
func (m *Manager) GenerateAccessToken(userID string, role string, sessionID string) (string, error) {
	tokenString, err := m.generateToken(userID, role, sessionID, _accessTokenType, m.accessTokenExpiry)
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.GenerateAccessToken: m.generateToken: %w", err)
	}

	return tokenString, nil
}

// GenerateRefreshToken creates a signed JWT refresh token.
func (m *Manager) GenerateRefreshToken(userID string, sessionID string) (string, error) {
	tokenString, err := m.generateToken(userID, "", sessionID, _refreshTokenType, m.refreshTokenExpiry)
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.GenerateRefreshToken: m.generateToken: %w", err)
	}

	return tokenString, nil
}

// ParseAccessToken validates an access JWT.
func (m *Manager) ParseAccessToken(tokenString string) (Identity, error) {
	identity, err := m.parseToken(tokenString, _accessTokenType)
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: m.parseToken: %w", err)
	}

	if identity.Role == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseAccessToken: role is empty")
	}

	return identity, nil
}

// ParseRefreshToken validates a refresh JWT.
func (m *Manager) ParseRefreshToken(tokenString string) (Identity, error) {
	identity, err := m.parseToken(tokenString, _refreshTokenType)
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseRefreshToken: m.parseToken: %w", err)
	}

	return identity, nil
}

func (m *Manager) generateToken(userID string, role string, sessionID string, tokenType string, duration time.Duration) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("jwt.Manager.generateToken: user ID must not be empty")
	}

	if sessionID == "" {
		return "", fmt.Errorf("jwt.Manager.generateToken: session ID must not be empty")
	}

	if tokenType == _accessTokenType && role == "" {
		return "", fmt.Errorf("jwt.Manager.generateToken: role must not be empty")
	}

	now := time.Now().UTC()

	claims := Claims{
		UserID:    userID,
		Role:      role,
		SessionID: sessionID,
		TokenType: tokenType,
		RegisteredClaims: jwtlib.RegisteredClaims{
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(duration)),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.generateToken: token.SignedString: %w", err)
	}

	return tokenString, nil
}

func (m *Manager) parseToken(tokenString string, expectedTokenType string) (Identity, error) {
	if tokenString == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: token must not be empty")
	}

	claims := &Claims{}

	token, err := jwtlib.ParseWithClaims(tokenString, claims, func(_ *jwtlib.Token) (any, error) {
		return m.secret, nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}), jwtlib.WithExpirationRequired())
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: jwtlib.ParseWithClaims: %w", err)
	}

	if !token.Valid {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: token is invalid")
	}

	if claims.UserID == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: user ID is empty")
	}

	if claims.SessionID == "" {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: session ID is empty")
	}

	if claims.TokenType != expectedTokenType {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: unexpected token type: %s", claims.TokenType)
	}

	if claims.ExpiresAt == nil {
		return Identity{}, fmt.Errorf("jwt.Manager.parseToken: expiration is empty")
	}

	return Identity{
		UserID:    claims.UserID,
		Role:      claims.Role,
		SessionID: claims.SessionID,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}
