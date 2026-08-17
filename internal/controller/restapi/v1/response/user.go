package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// UserResponse represents the standard success envelope for user data.
type UserResponse struct {
	Data User `json:"data"`
} // @name v1.UserResponse

// User contains the public user fields returned by the API.
type User struct {
	ID        string    `json:"id"         examples:"550e8400-e29b-41d4-a716-446655440000"`
	Username  string    `json:"username"   examples:"johndoe"`
	Email     string    `json:"email"      examples:"john@example.com"`
	Role      string    `json:"role"       examples:"user"`
	CreatedAt time.Time `json:"created_at" examples:"2026-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" examples:"2026-01-01T00:00:00Z"`
} // @name v1.User

// NewUserResponse converts a user entity into an API response using UTC timestamps.
func NewUserResponse(user entity.User) UserResponse {
	return UserResponse{
		Data: User{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			Role:      string(user.Role),
			CreatedAt: user.CreatedAt.UTC(),
			UpdatedAt: user.UpdatedAt.UTC(),
		},
	}
}
