package model

import "time"

type Model struct {
	ID              string         `json:"id"`
	OrgID           string         `json:"organization_id"`
	ProviderID      string         `json:"provider_id"`
	ProviderModelID string         `json:"provider_model_id"`
	DisplayName     string         `json:"display_name"`
	ContextWindow   *int           `json:"context_window,omitempty"`
	Capabilities    []string       `json:"capabilities"`
	InputPrice      *float64       `json:"input_price,omitempty"`  // Per 1M tokens
	OutputPrice     *float64       `json:"output_price,omitempty"` // Per 1M tokens
	Currency        string         `json:"currency"`               // USD
	Status          string         `json:"status"`                 // active, disabled
	Metadata        map[string]any `json:"metadata"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}
