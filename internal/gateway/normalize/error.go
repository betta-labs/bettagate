package normalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/observability/logger"
)

// Standard OpenAI API Error Structure
type APIError struct {
	Message string  `json:"message"`
	Type    string  `json:"type"`
	Param   *string `json:"param,omitempty"`
	Code    string  `json:"code,omitempty"`
}

type ErrorResponse struct {
	Error     APIError `json:"error"`
	RequestID string   `json:"request_id,omitempty"`
}

// GatewayError represents an internal enterprise domain error with HTTP status and cause isolation.
type GatewayError struct {
	HTTPStatus int
	Type       string
	Code       string
	Message    string
	Param      string
	Cause      error
}

func (e *GatewayError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s:%s] %s (cause: %v)", e.Type, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Type, e.Code, e.Message)
}

func (e *GatewayError) Unwrap() error {
	return e.Cause
}

func (e *GatewayError) WithCause(cause error) *GatewayError {
	clone := *e
	clone.Cause = cause
	return &clone
}

func (e *GatewayError) WithParam(param string) *GatewayError {
	clone := *e
	clone.Param = param
	return &clone
}

func (e *GatewayError) WithMessage(msg string) *GatewayError {
	clone := *e
	clone.Message = msg
	return &clone
}

func NewGatewayError(status int, typ, code, msg string, cause error) *GatewayError {
	return &GatewayError{
		HTTPStatus: status,
		Type:       typ,
		Code:       code,
		Message:    msg,
		Cause:      cause,
	}
}

// Pre-defined Enterprise Gateway Error Catalog
var (
	ErrInvalidAPIKey         = NewGatewayError(http.StatusUnauthorized, "authentication_error", "invalid_api_key", "Invalid API key provided", nil)
	ErrAPIKeyExpired         = NewGatewayError(http.StatusUnauthorized, "authentication_error", "api_key_expired", "API key has expired", nil)
	ErrAPIKeyRevoked         = NewGatewayError(http.StatusUnauthorized, "authentication_error", "api_key_revoked", "API key has been revoked", nil)
	ErrInvalidJSON           = NewGatewayError(http.StatusBadRequest, "invalid_request_error", "invalid_json", "Invalid JSON request body", nil)
	ErrMissingModel          = NewGatewayError(http.StatusBadRequest, "invalid_request_error", "missing_model", "The 'model' parameter is required", nil)
	ErrModelNotFound         = NewGatewayError(http.StatusNotFound, "invalid_request_error", "model_not_found", "The specified model does not exist or is not accessible", nil)
	ErrContextLengthExceeded = NewGatewayError(http.StatusBadRequest, "invalid_request_error", "context_length_exceeded", "Prompt tokens exceeded maximum context length", nil)
	ErrRateLimitExceeded     = NewGatewayError(http.StatusTooManyRequests, "rate_limit_error", "rate_limit_exceeded", "Rate limit exceeded. Please retry after some time", nil)
	ErrNoHealthyUpstream     = NewGatewayError(http.StatusBadGateway, "upstream_error", "no_healthy_upstream", "No healthy upstream provider available for the requested model", nil)
	ErrUpstreamTimeout       = NewGatewayError(http.StatusGatewayTimeout, "upstream_error", "upstream_timeout", "Upstream provider request timed out", nil)
	ErrUpstreamFailed        = NewGatewayError(http.StatusBadGateway, "upstream_error", "upstream_failed", "Upstream provider returned an unexpected error", nil)
	ErrInternalServer        = NewGatewayError(http.StatusInternalServerError, "server_error", "internal_error", "An internal gateway error occurred", nil)
)

// ExtractRequestID retrieves the request ID from HTTP request context or headers.
func ExtractRequestID(r *http.Request) string {
	if r == nil {
		return ""
	}
	if reqID, ok := r.Context().Value(logger.RequestIDKey).(string); ok && reqID != "" {
		return reqID
	}
	if reqID, ok := r.Context().Value("request_id").(string); ok && reqID != "" {
		return reqID
	}
	return r.Header.Get("X-Request-ID")
}

// WriteError writes a standard OpenAI-compatible API error response.
func WriteError(w http.ResponseWriter, r *http.Request, statusCode int, errType, msg, code string) {
	reqID := ExtractRequestID(r)
	w.Header().Set("Content-Type", "application/json")
	if reqID != "" {
		w.Header().Set("X-Request-ID", reqID)
	}
	w.WriteHeader(statusCode)

	resp := ErrorResponse{
		Error: APIError{
			Message: msg,
			Type:    errType,
			Code:    code,
		},
		RequestID: reqID,
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// WriteGatewayError handles *GatewayError by logging cause internally and returning masked external JSON.
func WriteGatewayError(w http.ResponseWriter, r *http.Request, err error) {
	var gwErr *GatewayError
	if !errors.As(err, &gwErr) {
		gwErr = ErrInternalServer.WithCause(err)
	}

	// Log internal cause if present
	if gwErr.Cause != nil {
		ctx := r.Context()
		logger.Error(ctx, "gateway request failed with internal cause",
			logger.String("type", gwErr.Type),
			logger.String("code", gwErr.Code),
			logger.Err(gwErr.Cause),
		)
	}

	reqID := ExtractRequestID(r)
	w.Header().Set("Content-Type", "application/json")
	if reqID != "" {
		w.Header().Set("X-Request-ID", reqID)
	}
	w.WriteHeader(gwErr.HTTPStatus)

	apiErr := APIError{
		Message: gwErr.Message,
		Type:    gwErr.Type,
		Code:    gwErr.Code,
	}
	if gwErr.Param != "" {
		param := gwErr.Param
		apiErr.Param = &param
	}

	resp := ErrorResponse{
		Error:     apiErr,
		RequestID: reqID,
	}

	_ = json.NewEncoder(w).Encode(resp)
}
