package audit

import "time"

// RequestAuditLog stores opt-in request and response content text audit trails (post-PII anonymization)
// for enterprise compliance (SOC2/GDPR) and debugging.
type RequestAuditLog struct {
	ID                 string    `json:"id"`
	RequestID          string    `json:"request_id"`
	OrgID              string    `json:"organization_id,omitempty"`
	AppID              string    `json:"application_id,omitempty"`
	APIKeyID           string    `json:"api_key_id,omitempty"`
	Model              string    `json:"model"`
	UpstreamModel      string    `json:"upstream_model,omitempty"`
	ProviderID         string    `json:"provider_id,omitempty"`
	StatusCode         int       `json:"status_code"`
	PromptTokens       int       `json:"prompt_tokens"`
	CompletionTokens   int       `json:"completion_tokens"`
	LatencyMS          int64     `json:"latency_ms"`
	AnonymizedPrompt   string    `json:"anonymized_prompt,omitempty"`
	AnonymizedResponse string    `json:"anonymized_response,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}
