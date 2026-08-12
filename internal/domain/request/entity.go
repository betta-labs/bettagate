package request

import "time"

type RequestLog struct {
	ID             string        `json:"id"`
	OrgID          string        `json:"org_id"`
	AppID          string        `json:"app_id"`
	APIKeyID       string        `json:"api_key_id"`
	RequestedModel string        `json:"requested_model"`
	ProviderID     string        `json:"provider_id"`
	ActualModel    string        `json:"actual_model"`
	PromptTokens   int           `json:"prompt_tokens"`
	CompletionTokens int         `json:"completion_tokens"`
	TotalTokens    int           `json:"total_tokens"`
	Cost           float64       `json:"cost"`
	LatencyMs      int64         `json:"latency_ms"`
	TTFTMs         int64         `json:"ttft_ms"` // Time To First Token
	StatusCode     int           `json:"status_code"`
	ErrorMessage   string        `json:"error_message,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
}
