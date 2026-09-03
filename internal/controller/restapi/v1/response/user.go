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
	Email     string    `json:"email"      examples:"john@example.com"`
	FullName  string    `json:"full_name"  examples:"John Doe"`
	Role      string    `json:"role"       examples:"user"`
	CreatedAt time.Time `json:"created_at" examples:"2026-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" examples:"2026-01-01T00:00:00Z"`
} // @name v1.User

// UserListResponse represents the paginated success envelope for user collections.
type UserListResponse struct {
	Data []User   `json:"data"`
	Meta PageMeta `json:"meta"`
} // @name v1.UserListResponse

// PageMeta contains pagination details for list endpoints.
type PageMeta struct {
	Page  int   `json:"page"  examples:"1"`
	Limit int   `json:"limit" examples:"20"`
	Total int64 `json:"total" examples:"100"`
} // @name v1.PageMeta

func newUser(user entity.User) User {
	return User{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.UTC(),
		UpdatedAt: user.UpdatedAt.UTC(),
	}
}

// NewUserResponse converts a user entity into an API response using UTC timestamps.
func NewUserResponse(user entity.User) UserResponse {
	return UserResponse{
		Data: newUser(user),
	}
}

// NewUserListResponse converts a paginated user list into an API response.
func NewUserListResponse(list entity.UserList) UserListResponse {
	users := make([]User, 0, len(list.Items))

	for _, user := range list.Items {
		users = append(users, newUser(user))
	}

	return UserListResponse{
		Data: users,
		Meta: PageMeta{
			Page:  list.Page,
			Limit: list.Limit,
			Total: list.Total,
		},
	}
}
