package usage

import "time"

type UsageEvent struct {
	ID             string         `json:"id"`
	RequestID      string         `json:"request_id"`
	OrgID          string         `json:"organization_id"`
	APIKeyID       *string        `json:"api_key_id,omitempty"`
	AppID          *string        `json:"application_id,omitempty"`
	UserID         *string        `json:"user_id,omitempty"`
	ProviderID     *string        `json:"provider_id,omitempty"`
	ModelID        *string        `json:"model_id,omitempty"`
	InputTokens    int            `json:"input_tokens"`
	OutputTokens   int            `json:"output_tokens"`
	TotalTokens    int            `json:"total_tokens"`
	UsageAvailable bool           `json:"usage_available"`
	EstimatedCost  *float64       `json:"estimated_cost,omitempty"`
	Currency       string         `json:"currency"`
	LatencyMs      *int64         `json:"latency_ms,omitempty"`
	Status         string         `json:"status"`
	ErrorCode      *string        `json:"error_code,omitempty"`
	Metadata       map[string]any `json:"metadata"`
	CreatedAt      time.Time      `json:"created_at"`
}

type UsageSummary struct {
	OrgID                 string    `json:"organization_id"`
	AppID                 *string   `json:"application_id,omitempty"`
	AppName               string    `json:"app_name,omitempty"`
	PeriodStart           time.Time `json:"period_start"`
	PeriodEnd             time.Time `json:"period_end"`
	TotalRequests         int64     `json:"total_requests"`
	TotalPromptTokens     int64     `json:"total_prompt_tokens"`
	TotalCompletionTokens int64     `json:"total_completion_tokens"`
	TotalTokens           int64     `json:"total_tokens"`
	TotalCost             float64   `json:"total_cost"`
}

func CalculateCost(inputTokens, outputTokens int, inputPrice1M, outputPrice1M float64) float64 {
	inputCost := (float64(inputTokens) / 1_000_000.0) * inputPrice1M
	outputCost := (float64(outputTokens) / 1_000_000.0) * outputPrice1M
	return inputCost + outputCost
}
