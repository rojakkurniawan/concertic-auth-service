package entity

// AuthToken contains the access token returned after successful authentication.
type AuthToken struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
}
