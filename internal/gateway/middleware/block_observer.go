package middleware

import (
	"context"
	"net/http"
)

type contextKeyBlockObserver struct{}

// BlockObserver is invoked when a data-plane middleware rejects a request
// (rate limit, TPM, concurrency, or monthly budget quota).
type BlockObserver func(r *http.Request, reason string)

// WithBlockObserver attaches a BlockObserver to the request context.
func WithBlockObserver(observer BlockObserver) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if observer == nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), contextKeyBlockObserver{}, observer)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func notifyBlockObserver(r *http.Request, reason string) {
	if r == nil {
		return
	}
	if obs, ok := r.Context().Value(contextKeyBlockObserver{}).(BlockObserver); ok && obs != nil {
		obs(r, reason)
	}
}
