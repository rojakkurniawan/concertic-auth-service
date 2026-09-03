package entity

import "time"

// Role represents an authorization role assigned to a user.
type Role string

const (
	// RoleUser identifies a regular Concertic user.
	RoleUser Role = "user"

	// RoleOrganizer identifies a user who can manage events.
	RoleOrganizer Role = "organizer"

	// RoleAdmin identifies a platform administrator.
	RoleAdmin Role = "admin"
)

// Valid reports whether the role is supported by the application.
func (r Role) Valid() bool {
	switch r {
	case RoleUser, RoleOrganizer, RoleAdmin:
		return true

	default:
		return false
	}
}

// User represents a registered application user.
type User struct {
	ID           string    `json:"id"         examples:"550e8400-e29b-41d4-a716-446655440000"`
	Email        string    `json:"email"      examples:"john@example.com"`
	FullName     string    `json:"full_name"  examples:"John Doe"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"       examples:"user"`
	CreatedAt    time.Time `json:"created_at" examples:"2026-01-01T00:00:00Z"`
	UpdatedAt    time.Time `json:"updated_at" examples:"2026-01-01T00:00:00Z"`
} // @name entity.User

// UserList contains a paginated collection of users.
type UserList struct {
	Items []User
	Page  int
	Limit int
	Total int64
}
