package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const _refreshTokenSize = 32

// Generate creates a cryptographically secure opaque refresh token.
func Generate() (string, error) {
	randomBytes := make([]byte, _refreshTokenSize)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("token.Generate: rand.Read: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes), nil
}

// Hash returns the SHA-256 hexadecimal digest of a token.
func Hash(value string) string {
	hash := sha256.Sum256([]byte(value))

	return hex.EncodeToString(hash[:])
}
