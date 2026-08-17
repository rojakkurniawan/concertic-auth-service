package entity

// AuthToken contains the access and refresh tokens returned by authentication operations.
type AuthToken struct {
	AccessToken      string
	RefreshToken     string
	TokenType        string
	ExpiresIn        int64
	RefreshExpiresIn int64
}
