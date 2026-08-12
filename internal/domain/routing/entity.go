package routing

import "time"

type Strategy string

const (
	StrategyExplicit Strategy = "explicit"
	StrategyFailover Strategy = "failover"
)

type Rule struct {
	ID         string         `json:"id"`
	OrgID      string         `json:"organization_id"`
	Name       *string        `json:"name,omitempty"`
	MatchModel string         `json:"match_model"`
	Strategy   Strategy       `json:"strategy"`
	Targets    []Target       `json:"targets"`
	Status     string         `json:"status"` // active, disabled
	Metadata   map[string]any `json:"metadata"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type Target struct {
	ProviderID string `json:"provider_id"`
	ModelID    string `json:"model_id"`
	Priority   int    `json:"priority"`
	Weight     int    `json:"weight,omitempty"`
}
