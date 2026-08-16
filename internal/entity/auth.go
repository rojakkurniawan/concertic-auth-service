package entity

// AuthToken
type AuthToken struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
}
