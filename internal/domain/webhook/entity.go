package webhook

import "time"

type WebhookEndpoint struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Name           string    `json:"name"`
	URL            string    `json:"url"`
	Secret         string    `json:"secret,omitempty"`
	Events         []string  `json:"events"`
	Status         string    `json:"status"` // active, disabled
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type WebhookEvent struct {
	EventID   string         `json:"event_id"`
	EventType string         `json:"event_type"` // circuit_breaker.tripped, budget.threshold_reached, guardrail.blocked, provider.unhealthy
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}
