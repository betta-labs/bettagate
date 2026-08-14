package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
)

// repositories groups all Postgres-backed stores constructed from a single pool.
// Nil fields are expected when the pool is nil (degraded / no-DB mode).
type repositories struct {
	APIKey       *repoPostgres.APIKeyRepository
	Provider     *repoPostgres.ProviderRepository
	Routing      *repoPostgres.RoutingRepository
	Usage        *repoPostgres.UsageRepository
	Model        *repoPostgres.ModelRepository
	User         *repoPostgres.UserRepository
	Application  *repoPostgres.ApplicationRepository
	Guardrail    *repoPostgres.GuardrailRepository
	Webhook      *repoPostgres.WebhookRepository
	Budget       *repoPostgres.BudgetRepository
	Audit        *repoPostgres.AdminEventRepository
	Prompt       *repoPostgres.PromptRepository
	Project      *repoPostgres.ProjectRepository
	ModelPrice   *repoPostgres.ModelPriceRepository
	RequestAudit *repoPostgres.RequestAuditRepository
	Organization *repoPostgres.OrganizationRepository
}

// newRepositories constructs every repository when a pool is available.
// When pool is nil, returns an empty struct (all fields nil).
func newRepositories(pool *pgxpool.Pool, masterSecret string) *repositories {
	if pool == nil {
		return &repositories{}
	}
	return &repositories{
		APIKey:       repoPostgres.NewAPIKeyRepository(pool),
		Provider:     repoPostgres.NewProviderRepository(pool, masterSecret),
		Routing:      repoPostgres.NewRoutingRepository(pool),
		Usage:        repoPostgres.NewUsageRepository(pool),
		Model:        repoPostgres.NewModelRepository(pool),
		User:         repoPostgres.NewUserRepository(pool),
		Application:  repoPostgres.NewApplicationRepository(pool),
		Guardrail:    repoPostgres.NewGuardrailRepository(pool),
		Webhook:      repoPostgres.NewWebhookRepository(pool),
		Budget:       repoPostgres.NewBudgetRepository(pool),
		Audit:        repoPostgres.NewAdminEventRepository(pool),
		Prompt:       repoPostgres.NewPromptRepository(pool),
		Project:      repoPostgres.NewProjectRepository(pool),
		ModelPrice:   repoPostgres.NewModelPriceRepository(pool),
		RequestAudit: repoPostgres.NewRequestAuditRepository(pool),
		Organization: repoPostgres.NewOrganizationRepository(pool),
	}
}
