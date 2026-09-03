package response

import (
	"time"

	"github.com/rojakkurniawan/concertic-auth-service/internal/entity"
)

// OrganizerProfileResponse represents the standard success envelope for organizer profile data.
type OrganizerProfileResponse struct {
	Data OrganizerProfile `json:"data"`
} // @name v1.OrganizerProfileResponse

// OrganizerProfile contains the public organizer profile fields returned by the API.
type OrganizerProfile struct {
	ID            string     `json:"id"              examples:"550e8400-e29b-41d4-a716-446655440000"`
	UserID        string     `json:"user_id"         examples:"550e8400-e29b-41d4-a716-446655440000"`
	OrganizerName string     `json:"organizer_name"  examples:"Acme Creative"`
	Instagram     *string    `json:"instagram"       examples:"acmecreative"`
	Twitter       *string    `json:"twitter"         examples:"acmecreative"`
	TikTok        *string    `json:"tiktok"          examples:"acmecreative"`
	Website       *string    `json:"website"         examples:"https://acme.example"`
	CreatedAt     time.Time  `json:"created_at"      examples:"2026-01-01T00:00:00Z"`
	UpdatedAt     time.Time  `json:"updated_at"      examples:"2026-01-01T00:00:00Z"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
} // @name v1.OrganizerProfile

// NewOrganizerProfileResponse converts an organizer profile entity into an API response using UTC timestamps.
func NewOrganizerProfileResponse(profile entity.OrganizerProfile) OrganizerProfileResponse {
	var deletedAt *time.Time
	if profile.DeletedAt != nil {
		value := profile.DeletedAt.UTC()
		deletedAt = &value
	}

	return OrganizerProfileResponse{
		Data: OrganizerProfile{
			ID:            profile.ID,
			UserID:        profile.UserID,
			OrganizerName: profile.OrganizerName,
			Instagram:     profile.Instagram,
			Twitter:       profile.Twitter,
			TikTok:        profile.TikTok,
			Website:       profile.Website,
			CreatedAt:     profile.CreatedAt.UTC(),
			UpdatedAt:     profile.UpdatedAt.UTC(),
			DeletedAt:     deletedAt,
		},
	}
}
