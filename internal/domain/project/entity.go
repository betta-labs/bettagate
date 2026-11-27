package project

import "time"

// Project is a team-level grouping of API keys within an organization, used
// for per-project cost attribution (TokenHub-style team/project governance).
type Project struct {
	ID          string         `json:"id"`
	OrgID       string         `json:"organization_id"`
	Name        string         `json:"name"`
	Type        *string        `json:"type,omitempty"`
	Description *string        `json:"description,omitempty"`
	Status      string         `json:"status"` // active, disabled
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// ProjectMember represents a user's role within a project.
type ProjectMember struct {
	ProjectID string    `json:"project_id"`
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"` // leader, member
	JoinedAt  time.Time `json:"joined_at"`
}
