package request

// UpdateOrganizerProfile contains optional organizer profile fields. At least one field must be provided.
type UpdateOrganizerProfile struct {
	OrganizerName *string `json:"organizer_name" binding:"omitempty,min=2,max=100"            examples:"Acme Creative"`
	Instagram     *string `json:"instagram"      binding:"omitempty,max=100,excludesall=@/:?" examples:"acmecreative"`
	Twitter       *string `json:"twitter"        binding:"omitempty,max=100,excludesall=@/:?" examples:"acmecreative"`
	TikTok        *string `json:"tiktok"         binding:"omitempty,max=100,excludesall=@/:?" examples:"acmecreative"`
	Website       *string `json:"website"        binding:"omitempty,url,max=255"              examples:"https://acme.example"`
} // @name v1.UpdateOrganizerProfile
