package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

// QuotaLevel is one budget dimension (API key, application or organization).
type QuotaLevel struct {
	Budget float64
	Spend  float64
	Set    bool
}

// QuotaSnapshot carries the effective budgets for the request dimensions.
type QuotaSnapshot struct {
	Key       *QuotaLevel
	App       *QuotaLevel
	Project   *QuotaLevel
	Org       *QuotaLevel
	SoftRatio float64
}

// QuotaGetter resolves the monthly budget snapshot for a request. Returning a
// nil snapshot disables quota enforcement for that request.
type QuotaGetter func(ctx context.Context, keyID, appID, projectID, orgID string) (*QuotaSnapshot, error)

// QuotaMiddleware enforces enterprise Monthly Budget Quotas with Soft (80%)
// warning and Hard (100%) block limits. Checks run at API-key level, then
// application, then project, then organization — the first exceeded dimension blocks.
func QuotaMiddleware(getter QuotaGetter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if getter == nil {
				next.ServeHTTP(w, r)
				return
			}

			orgID := OrgIDFromContext(r.Context())
			if orgID == "" || orgID == "*" {
				next.ServeHTTP(w, r)
				return
			}

			keyID := APIKeyIDFromContext(r.Context())
			appID := AppIDFromContext(r.Context())
			projectID := ProjectIDFromContext(r.Context())
			snapshot, err := getter(r.Context(), keyID, appID, projectID, orgID)
			if err != nil || snapshot == nil {
				next.ServeHTTP(w, r)
				return
			}

			softRatio := snapshot.SoftRatio
			if softRatio <= 0 || softRatio >= 1 {
				softRatio = 0.80
			}

			levels := []struct {
				name  string
				level *QuotaLevel
			}{
				{"api_key", snapshot.Key},
				{"application", snapshot.App},
				{"project", snapshot.Project},
				{"organization", snapshot.Org},
			}

			for _, item := range levels {
				if item.level == nil || !item.level.Set || item.level.Budget <= 0 {
					continue
				}
				if item.level.Spend >= item.level.Budget {
					notifyBlockObserver(r, "budget_exceeded")
					normalize.WriteError(w, r, http.StatusTooManyRequests, "rate_limit_error",
						fmt.Sprintf("monthly budget quota of $%.2f exceeded at %s level (current spend: $%.2f)",
							item.level.Budget, item.name, item.level.Spend),
						"budget_exceeded")
					return
				}
				if item.level.Spend >= item.level.Budget*softRatio {
					w.Header().Set("X-Budget-Warning",
						fmt.Sprintf("%.0f%% budget threshold reached at %s level ($%.2f / $%.2f)",
							softRatio*100, item.name, item.level.Spend, item.level.Budget))
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
