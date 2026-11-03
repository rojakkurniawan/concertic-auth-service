package request

// Register contains the fields required to register a user.
type Register struct {
	Email    string `json:"email"     binding:"required,email,max=255" examples:"john@example.com"`
	FullName string `json:"full_name" binding:"required,min=2,max=100" examples:"John Doe"`
	Password string `json:"password"  binding:"required,min=8,max=72"  examples:"secret123"`
} // @name v1.Register

// Login contains the credentials required to authenticate a user.
type Login struct {
	Email    string `json:"email"    binding:"required,email,max=255" examples:"john@example.com"`
	Password string `json:"password" binding:"required,max=72"        examples:"secret123"`
} // @name v1.Login

// RefreshToken contains the token required to refresh a token pair.
type RefreshToken struct {
	RefreshToken string `json:"refresh_token" binding:"required,max=512" examples:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
} // @name v1.RefreshToken

// UpdateProfile contains optional profile fields. At least one field must be provided.
type UpdateProfile struct {
	Email    string `json:"email"     binding:"omitempty,email,max=255" examples:"john@example.com"`
	FullName string `json:"full_name" binding:"omitempty,min=2,max=100" examples:"John Doe"`
} // @name v1.UpdateProfile

// ChangePassword contains the current password and the replacement password.
type ChangePassword struct {
	CurrentPassword string `json:"current_password" binding:"required,max=72"                               examples:"secret123"`
	NewPassword     string `json:"new_password"     binding:"required,min=8,max=72,nefield=CurrentPassword" examples:"newsecret123"`
} // @name v1.ChangePassword

// UpdateRole contains the role assigned to a user by an administrator.
type UpdateRole struct {
	Role string `json:"role" binding:"required,oneof=user organizer admin" examples:"organizer"`
} // @name v1.UpdateRole

// ListUsers contains optional filters for the administrator user list.
type ListUsers struct {
	Page   int    `form:"page"   examples:"1"`
	Limit  int    `form:"limit"  examples:"20"`
	Search string `form:"search" examples:"john"`
	Role   string `form:"role"   examples:"user"`
} // @name v1.ListUsers
