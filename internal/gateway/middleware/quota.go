package middleware

import (
	"fmt"
	"net/http"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
)

type OrgBudgetGetter func(orgID string) (monthlyBudget *float64, softRatio *float64, currentSpend float64, err error)

// QuotaMiddleware enforces enterprise Monthly Budget Quotas with Soft (80%) warning and Hard (100%) block limits.
func QuotaMiddleware(getter OrgBudgetGetter) func(http.Handler) http.Handler {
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

			monthlyBudget, softRatioPtr, currentSpend, err := getter(orgID)
			if err != nil || monthlyBudget == nil || *monthlyBudget <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			limit := *monthlyBudget
			softRatio := 0.80
			if softRatioPtr != nil && *softRatioPtr > 0 && *softRatioPtr < 1.0 {
				softRatio = *softRatioPtr
			}

			// Hard Limit (100% budget reached) -> Block request with 429
			if currentSpend >= limit {
				normalize.WriteError(w, r, http.StatusTooManyRequests, "rate_limit_error",
					fmt.Sprintf("monthly budget quota of $%.2f exceeded (current spend: $%.2f)", limit, currentSpend),
					"budget_exceeded")
				return
			}

			// Soft Limit (e.g. 80% budget reached) -> Inject X-Budget-Warning header
			if currentSpend >= limit*softRatio {
				w.Header().Set("X-Budget-Warning", fmt.Sprintf("%.0f%% budget threshold reached ($%.2f / $%.2f)", softRatio*100, currentSpend, limit))
			}

			next.ServeHTTP(w, r)
		})
	}
}
