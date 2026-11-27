package apikey

import "time"

type APIKey struct {
	ID               string         `json:"id"`
	OrgID            string         `json:"organization_id"`
	AppID            *string        `json:"application_id,omitempty"`
	ProjectID        *string        `json:"project_id,omitempty"`
	Name             string         `json:"name"`
	KeyPrefix        string         `json:"key_prefix"`
	KeyHash          string         `json:"-"`
	MaskedKey        string         `json:"masked_key"`
	Status           string         `json:"status"` // active, revoked, disabled
	LastUsedAt       *time.Time     `json:"last_used_at,omitempty"`
	ExpiresAt        *time.Time     `json:"expires_at,omitempty"`
	MonthlyBudgetUSD *float64       `json:"monthly_budget_usd,omitempty"`
	RPMLimit         *int           `json:"rpm_limit,omitempty"`
	TPMLimit         *int           `json:"tpm_limit,omitempty"`
	MaxConcurrency   *int           `json:"max_concurrency,omitempty"` // In-flight request cap for this key
	AllowedModels    []string       `json:"allowed_models,omitempty"`
	DeniedModels     []string       `json:"denied_models,omitempty"`
	Metadata         map[string]any `json:"metadata"`
	CreatedAt        time.Time      `json:"created_at"`
}
