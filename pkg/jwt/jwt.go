package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// ErrUnexpectedSigningMethod is returned when a token uses an unsupported signing method.
var ErrUnexpectedSigningMethod = errors.New("unexpected signing method")

// Manager generates and validates JWT access tokens.
type Manager struct {
	secret   string
	duration time.Duration
}

// New creates a Manager with the given signing secret and token lifetime.
func New(secret string, duration time.Duration) *Manager {
	return &Manager{
		secret:   secret,
		duration: duration,
	}
}

// TokenExpiry returns the configured token lifetime.
func (m *Manager) TokenExpiry() time.Duration {
	return m.duration
}

// GenerateToken creates a signed JWT for the given user ID.
func (m *Manager) GenerateToken(userID string) (string, error) {
	now := time.Now().UTC()

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, jwtlib.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwtlib.NewNumericDate(now),
		ExpiresAt: jwtlib.NewNumericDate(now.Add(m.duration)),
	})

	tokenString, err := token.SignedString([]byte(m.secret))
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.GenerateToken: token.SignedString: %w", err)
	}

	return tokenString, nil
}

// ParseToken validates a JWT and returns its subject user ID.
func (m *Manager) ParseToken(tokenString string) (string, error) {
	token, err := jwtlib.Parse(tokenString, func(token *jwtlib.Token) (any, error) {
		if token.Method.Alg() != jwtlib.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: %s", ErrUnexpectedSigningMethod, token.Method.Alg())
		}

		return []byte(m.secret), nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}))
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.ParseToken: jwtlib.Parse: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("jwt.Manager.ParseToken: token is invalid")
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.ParseToken: token.Claims.GetSubject: %w", err)
	}

	if sub == "" {
		return "", fmt.Errorf("jwt.Manager.ParseToken: subject is empty")
	}

	return sub, nil
}
