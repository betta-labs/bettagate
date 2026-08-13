package application

import "time"

type Application struct {
	ID               string         `json:"id"`
	OrgID            string         `json:"organization_id"`
	Name             string         `json:"name"`
	Type             *string        `json:"type,omitempty"`
	Description      *string        `json:"description,omitempty"`
	Status           string         `json:"status"` // active, disabled
	MonthlyBudgetUSD *float64       `json:"monthly_budget_usd,omitempty"`
	Metadata         map[string]any `json:"metadata"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}
