package budget

import "time"

// Budget is the monthly financial guardrail for an organization. The data
// plane enforces it per-request: spend >= MonthlyLimitUSD blocks the request
// (hard limit) and spend >= MonthlyLimitUSD*SoftRatio adds a warning header.
type Budget struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"organization_id"`
	MonthlyLimit float64   `json:"monthly_limit_usd"`
	SoftRatio    float64   `json:"soft_ratio"`
	Status       string    `json:"status"` // active, disabled
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
