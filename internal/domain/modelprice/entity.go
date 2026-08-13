package modelprice

import "time"

// ModelPrice defines custom per-1M token pricing for a model, optionally scoped
// to an organization. When OrgID is empty / nil, it represents global default price.
type ModelPrice struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"organization_id,omitempty"`
	ModelID      string    `json:"model_id"`
	ProviderType string    `json:"provider_type"`
	InputPrice   float64   `json:"input_price"`  // USD per 1M prompt tokens
	OutputPrice  float64   `json:"output_price"` // USD per 1M completion tokens
	UpdatedBy    string    `json:"updated_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
