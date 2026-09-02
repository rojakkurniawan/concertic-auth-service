package token

import (
	"crypto/sha256"
	"encoding/hex"
)

// Hash returns the SHA-256 hexadecimal digest of a token.
func Hash(value string) string {
	hash := sha256.Sum256([]byte(value))

	return hex.EncodeToString(hash[:])
}
