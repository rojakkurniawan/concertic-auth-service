package response

import "github.com/rojakkurniawan/concertic-auth-service/internal/entity"

// TokenResponse represents the standard success envelope for authentication.
type TokenResponse struct {
	Data Token `json:"data"`
} // @name v1.TokenResponse

// Token contains access and refresh token metadata.
type Token struct {
	AccessToken      string `json:"access_token"       examples:"eyJhbGciOiJIUzI1NiIs..."`
	RefreshToken     string `json:"refresh_token"      examples:"G9PrhVl0wftUiNBVdy4b3gSzoPpYSYRzuXBVFKdwepA"`
	TokenType        string `json:"token_type"         examples:"Bearer"`
	ExpiresIn        int64  `json:"expires_in"         examples:"900"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" examples:"604800"`
} // @name v1.Token

// NewTokenResponse converts authentication tokens into an API response.
func NewTokenResponse(token entity.AuthToken) TokenResponse {
	return TokenResponse{
		Data: Token{
			AccessToken:      token.AccessToken,
			RefreshToken:     token.RefreshToken,
			TokenType:        token.TokenType,
			ExpiresIn:        token.ExpiresIn,
			RefreshExpiresIn: token.RefreshExpiresIn,
		},
	}
}
