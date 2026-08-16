package response

import "github.com/rojakkurniawan/concertic-auth-service/internal/entity"

// TokenResponse
type TokenResponse struct {
	Data Token `json:"data"`
} // @name v1.TokenResponse

// Token
type Token struct {
	AccessToken string `json:"access_token" examples:"eyJhbGciOiJIUzI1NiIs..."`
	TokenType   string `json:"token_type"   examples:"Bearer"`
	ExpiresIn   int64  `json:"expires_in"   examples:"86400"`
} // @name v1.Token

// NewTokenResponse
func NewTokenResponse(token entity.AuthToken) TokenResponse {
	return TokenResponse{
		Data: Token{
			AccessToken: token.AccessToken,
			TokenType:   token.TokenType,
			ExpiresIn:   token.ExpiresIn,
		},
	}
}
