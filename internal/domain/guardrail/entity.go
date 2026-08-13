package guardrail

import "time"

type ActionType string

const (
	ActionBlock    ActionType = "block"
	ActionLog      ActionType = "log"
	ActionSanitize ActionType = "sanitize"
)

type CategoryType string

const (
	CategoryPromptInjection CategoryType = "prompt_injection"
	CategoryJailbreak       CategoryType = "jailbreak"
	CategoryPII             CategoryType = "pii"
	CategoryBlacklist       CategoryType = "keyword_blacklist"
)

type GuardrailRule struct {
	ID             string       `json:"id"`
	OrganizationID string       `json:"organization_id"`
	Name           string       `json:"name"`
	Category       CategoryType `json:"category"`
	Action         ActionType   `json:"action"`
	Patterns       []string     `json:"patterns"`
	Status         string       `json:"status"` // active, disabled
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type EvaluationResult struct {
	Action          ActionType `json:"action"`
	MatchedRule     string     `json:"matched_rule,omitempty"`
	Category        string     `json:"category,omitempty"`
	SanitizedText   string     `json:"sanitized_text,omitempty"`
	ViolationReason string     `json:"violation_reason,omitempty"`
}
