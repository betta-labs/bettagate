package organization

import "time"

type Organization struct {
	ID                   string         `json:"id"`
	Name                 string         `json:"name"`
	Slug                 string         `json:"slug"`
	Status               string         `json:"status"` // active, disabled
	MonthlyBudgetUSD     *float64       `json:"monthly_budget_usd,omitempty"`
	SoftLimitRatio       *float64       `json:"soft_limit_ratio,omitempty"` // Default 0.80 (80%)
	CurrentMonthSpendUSD float64        `json:"current_month_spend_usd"`
	Metadata             map[string]any `json:"metadata"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}
