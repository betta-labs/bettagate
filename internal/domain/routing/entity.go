package routing

import "time"

type Strategy string

const (
	StrategyExplicit     Strategy = "explicit"
	StrategyFailover     Strategy = "failover"
	StrategyWeighted     Strategy = "weighted"
	StrategyRoundRobin   Strategy = "round_robin"
	StrategyCanary       Strategy = "canary"
	StrategyLeastLatency Strategy = "least_latency"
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
	// Conditions are explicit request-attribute matchers for conditional
	// routing / canary: a target is eligible only when every key matches an
	// attribute value (comma-separated values act as OR, case-insensitive).
	Conditions map[string]string `json:"conditions,omitempty"`
	// ConditionRules are structured matchers with explicit operators
	// (eq / ne / in / exists), evaluated in addition to Conditions.
	ConditionRules []ConditionRule `json:"condition_rules,omitempty"`
	Status         string          `json:"status,omitempty"`          // active, disabled, draining
	MaxConcurrency int             `json:"max_concurrency,omitempty"` // 0 = unlimited
	Metadata       map[string]any  `json:"metadata,omitempty"`
}

type ConditionRule struct {
	Key      string `json:"key"`
	Operator string `json:"operator"` // eq, ne, in, exists
	Value    any    `json:"value,omitempty"`
}
