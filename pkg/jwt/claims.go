package jwt

import jwtlib "github.com/golang-jwt/jwt/v5"

// Claims contains Concertic access-token claims.
type Claims struct {
	Role string `json:"role"`
	jwtlib.RegisteredClaims
}

// Identity contains authenticated identity information extracted from an access token.
type Identity struct {
	UserID  string
	Role    string
	TokenID string
}
