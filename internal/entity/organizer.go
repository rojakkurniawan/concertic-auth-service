package entity

import "time"

// OrganizerProfile represents the public brand profile of an organizer account.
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
} // @name entity.OrganizerProfile

// OrganizerProfileUpdate contains optional fields for creating or updating an organizer profile.
type OrganizerProfileUpdate struct {
	OrganizerName *string
	Instagram     *string
	Twitter       *string
	TikTok        *string
	Website       *string
}
