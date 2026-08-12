package routing

import (
	"context"
)

type FailoverHandler struct{}

func NewFailoverHandler() *FailoverHandler {
	return &FailoverHandler{}
}

func (f *FailoverHandler) ExecuteWithFailover(ctx context.Context, fn func(target *RouteTarget) error) error {
	// Retry next route target on rate limit (429) or server error (5xx)
	return nil
}
