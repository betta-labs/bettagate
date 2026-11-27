package user

import "time"

type User struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	Name       string    `json:"name"`
	AvatarURL  string    `json:"avatar_url"`
	GlobalRole string    `json:"global_role"` // admin, team_leader, user, viewer
	Status     string    `json:"status"`      // active, disabled
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type OAuthIdentity struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	Provider       string    `json:"provider"` // github, google, oidc
	ProviderUserID string    `json:"provider_user_id"`
	ProviderEmail  string    `json:"provider_email"`
	CreatedAt      time.Time `json:"created_at"`
}

// OrgMember is a user's membership in an organization with the org-scoped
// role (admin | team_leader | member).
type OrgMember struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	OrgID    string    `json:"organization_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}
