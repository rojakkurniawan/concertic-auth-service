package request

// Register contains the fields required to register a user.
type Register struct {
	Username string `json:"username" binding:"required,min=3,max=255" examples:"johndoe"`
	Email    string `json:"email"    binding:"required,email,max=255" examples:"john@example.com"`
	Password string `json:"password" binding:"required,min=8,max=72"  examples:"secret123"`
} // @name v1.Register

// Login contains the credentials required to authenticate a user.
type Login struct {
	Email    string `json:"email"    binding:"required,email,max=255" examples:"john@example.com"`
	Password string `json:"password" binding:"required,max=72"        examples:"secret123"`
} // @name v1.Login
