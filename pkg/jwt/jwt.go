package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	_accessTokenType  = "at+jwt"
	_minimumRSAKeyBit = 2048
	_clockSkew        = 30 * time.Second
)

var (
	// ErrUnexpectedSigningMethod indicates that a token uses an unsupported signing method.
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")

	// ErrUnexpectedKeyID indicates that a token was signed with an unknown key.
	ErrUnexpectedKeyID = errors.New("unexpected key ID")

	// ErrUnexpectedTokenType indicates that a token is not an access token.
	ErrUnexpectedTokenType = errors.New("unexpected token type")
)

// Verifier validates JWT access tokens using an RSA public key.
type Verifier struct {
	publicKey *rsa.PublicKey
	keyID     string
	issuer    string
	audience  string
}

// Manager signs and validates JWT access tokens.
type Manager struct {
	verifier   *Verifier
	privateKey *rsa.PrivateKey
	duration   time.Duration
}

// New creates a JWT manager using an RSA private and public key pair.
func New(privateKeyPath string, publicKeyPath string, keyID string, issuer string, audience string, duration time.Duration) (*Manager, error) {
	if privateKeyPath == "" {
		return nil, fmt.Errorf("jwt.New: private key path must not be empty")
	}

	if duration <= 0 {
		return nil, fmt.Errorf("jwt.New: token expiry must be greater than zero")
	}

	verifier, err := NewVerifier(publicKeyPath, keyID, issuer, audience)
	if err != nil {
		return nil, fmt.Errorf("jwt.New: NewVerifier: %w", err)
	}

	privateKeyPEM, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("jwt.New: os.ReadFile private key: %w", err)
	}

	privateKey, err := jwtlib.ParseRSAPrivateKeyFromPEM(privateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("jwt.New: jwtlib.ParseRSAPrivateKeyFromPEM: %w", err)
	}

	if privateKey.N.BitLen() < _minimumRSAKeyBit {
		return nil, fmt.Errorf("jwt.New: RSA private key must be at least %d bits", _minimumRSAKeyBit)
	}

	if privateKey.PublicKey.E != verifier.publicKey.E ||
		privateKey.PublicKey.N.Cmp(verifier.publicKey.N) != 0 {
		return nil, fmt.Errorf("jwt.New: private and public keys do not match")
	}

	return &Manager{
		verifier:   verifier,
		privateKey: privateKey,
		duration:   duration,
	}, nil
}

// NewVerifier creates a JWT verifier using an RSA public key.
func NewVerifier(publicKeyPath string, keyID string, issuer string, audience string) (*Verifier, error) {
	if publicKeyPath == "" {
		return nil, fmt.Errorf("jwt.NewVerifier: public key path must not be empty")
	}

	if keyID == "" {
		return nil, fmt.Errorf("jwt.NewVerifier: key ID must not be empty")
	}

	if issuer == "" {
		return nil, fmt.Errorf("jwt.NewVerifier: issuer must not be empty")
	}

	if audience == "" {
		return nil, fmt.Errorf("jwt.NewVerifier: audience must not be empty")
	}

	publicKeyPEM, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("jwt.NewVerifier: os.ReadFile public key: %w", err)
	}

	publicKey, err := jwtlib.ParseRSAPublicKeyFromPEM(publicKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("jwt.NewVerifier: jwtlib.ParseRSAPublicKeyFromPEM: %w", err)
	}

	if publicKey.N.BitLen() < _minimumRSAKeyBit {
		return nil, fmt.Errorf("jwt.NewVerifier: RSA public key must be at least %d bits", _minimumRSAKeyBit)
	}

	return &Verifier{
		publicKey: publicKey,
		keyID:     keyID,
		issuer:    issuer,
		audience:  audience,
	}, nil
}

// TokenExpiry returns the configured access-token lifetime.
func (m *Manager) TokenExpiry() time.Duration {
	return m.duration
}

// GenerateToken creates a signed RS256 access token for a user.
func (m *Manager) GenerateToken(userID, role string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("jwt.Manager.GenerateToken: user ID must not be empty")
	}

	if role == "" {
		return "", fmt.Errorf("jwt.Manager.GenerateToken: role must not be empty")
	}

	now := time.Now().UTC()

	claims := Claims{
		Role: role,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    m.verifier.issuer,
			Subject:   userID,
			Audience:  jwtlib.ClaimStrings{m.verifier.audience},
			ExpiresAt: jwtlib.NewNumericDate(now.Add(m.duration)),
			NotBefore: jwtlib.NewNumericDate(now),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, claims)
	token.Header["kid"] = m.verifier.keyID
	token.Header["typ"] = _accessTokenType

	tokenString, err := token.SignedString(m.privateKey)
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.GenerateToken: token.SignedString: %w", err)
	}

	return tokenString, nil
}

// ParseIdentity validates an access token and returns its identity claims.
func (m *Manager) ParseIdentity(tokenString string) (Identity, error) {
	identity, err := m.verifier.ParseIdentity(tokenString)
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Manager.ParseIdentity: m.verifier.ParseIdentity: %w", err)
	}

	return identity, nil
}

// ParseToken validates an access token and returns its subject user ID.
func (m *Manager) ParseToken(tokenString string) (string, error) {
	identity, err := m.ParseIdentity(tokenString)
	if err != nil {
		return "", fmt.Errorf("jwt.Manager.ParseToken: m.ParseIdentity: %w", err)
	}

	return identity.UserID, nil
}

// ParseIdentity validates an access token and returns its identity claims.
func (v *Verifier) ParseIdentity(tokenString string) (Identity, error) {
	if tokenString == "" {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: token must not be empty")
	}

	claims := &Claims{}

	token, err := jwtlib.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwtlib.Token) (any, error) {
			if token.Method.Alg() != jwtlib.SigningMethodRS256.Alg() {
				return nil, fmt.Errorf("%w: %s", ErrUnexpectedSigningMethod, token.Method.Alg())
			}

			keyID, ok := token.Header["kid"].(string)
			if !ok || keyID != v.keyID {
				return nil, fmt.Errorf("%w: %v", ErrUnexpectedKeyID, token.Header["kid"])
			}

			tokenType, ok := token.Header["typ"].(string)
			if !ok || tokenType != _accessTokenType {
				return nil, fmt.Errorf("%w: %v", ErrUnexpectedTokenType, token.Header["typ"])
			}

			return v.publicKey, nil
		},
		jwtlib.WithValidMethods([]string{jwtlib.SigningMethodRS256.Alg()}),
		jwtlib.WithIssuer(v.issuer),
		jwtlib.WithAudience(v.audience),
		jwtlib.WithExpirationRequired(),
		jwtlib.WithIssuedAt(),
		jwtlib.WithLeeway(_clockSkew),
	)
	if err != nil {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: jwtlib.ParseWithClaims: %w", err)
	}

	if !token.Valid {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: token is invalid")
	}

	if claims.Subject == "" {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: subject is empty")
	}

	if claims.Role == "" {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: role is empty")
	}

	if claims.ID == "" {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: token ID is empty")
	}

	if claims.IssuedAt == nil {
		return Identity{}, fmt.Errorf("jwt.Verifier.ParseIdentity: issued at is empty")
	}

	return Identity{
		UserID:  claims.Subject,
		Role:    claims.Role,
		TokenID: claims.ID,
	}, nil
}

// ParseToken validates an access token and returns its subject user ID.
func (v *Verifier) ParseToken(tokenString string) (string, error) {
	identity, err := v.ParseIdentity(tokenString)
	if err != nil {
		return "", fmt.Errorf("jwt.Verifier.ParseToken: v.ParseIdentity: %w", err)
	}

	return identity.UserID, nil
}
