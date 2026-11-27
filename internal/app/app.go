package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/betta-labs/bettagate/internal/cache"
	"github.com/betta-labs/bettagate/internal/config"
	domainApp "github.com/betta-labs/bettagate/internal/domain/application"
	domainAudit "github.com/betta-labs/bettagate/internal/domain/audit"
	domainPrompt "github.com/betta-labs/bettagate/internal/domain/prompt"
	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	gwGuardrail "github.com/betta-labs/bettagate/internal/gateway/guardrail"
	gwHandler "github.com/betta-labs/bettagate/internal/gateway/handler"
	gwMiddleware "github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/gateway/pipeline"
	"github.com/betta-labs/bettagate/internal/observability"
	"github.com/betta-labs/bettagate/internal/observability/logger"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/openai"
	_ "github.com/betta-labs/bettagate/internal/provider/register" // wire all provider constructors
	"github.com/betta-labs/bettagate/internal/redisclient"
	repoPostgres "github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/betta-labs/bettagate/internal/routing"
	serverHandler "github.com/betta-labs/bettagate/internal/server/handler"
	"github.com/betta-labs/bettagate/internal/webhook"
)

// App is the top-level application composition root. It owns all long-lived
// resources and coordinates graceful startup and shutdown.
type App struct {
	cfg          *config.Config
	log          *logger.Logger
	metrics      *observability.Metrics
	dataServer   *http.Server
	adminServer  *http.Server
	dbPool       *pgxpool.Pool
	redisClient  *redisclient.Client
	usageChan    chan *domainUsage.UsageEvent
	healthProber *routing.HealthProber
	workerWG     sync.WaitGroup
}

func New(cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("app: config cannot be nil")
	}

	// --- Logging ---
	log, err := logger.New(logger.Config{
		Level:           cfg.Log.Level,
		Development:     cfg.Log.Development,
		EnableRedaction: cfg.Log.EnableRedaction,
	})
	if err != nil {
		return nil, fmt.Errorf("app: failed to initialize logger: %w", err)
	}
	logger.SetGlobal(log)

	metrics := observability.DefaultMetrics()
	usageChan := make(chan *domainUsage.UsageEvent, 2048)

	// --- Database (fail-fast in production/staging) ---
	dbPool, err := openDatabase(context.Background(), cfg, log)
	if err != nil {
		return nil, err
	}

	// --- Repositories ---
	repos := newRepositories(dbPool, cfg.Security.MasterSecret)
	apikeyRepo := repos.APIKey
	providerRepo := repos.Provider
	routingRepo := repos.Routing
	usageRepo := repos.Usage
	modelRepo := repos.Model
	userRepo := repos.User
	applicationRepo := repos.Application
	guardrailRepo := repos.Guardrail
	webhookRepo := repos.Webhook
	budgetRepo := repos.Budget
	auditRepo := repos.Audit
	promptRepo := repos.Prompt
	projectRepo := repos.Project
	modelpriceRepo := repos.ModelPrice
	requestAuditRepo := repos.RequestAudit

	webhookDispatcher := webhook.NewAsyncDispatcher()

	if dbPool != nil {
		eps, _ := webhookRepo.ListAll(context.Background())
		for _, ep := range eps {
			webhookDispatcher.RegisterEndpoint(ep)
		}
	}

	// --- Circuit Breakers & Health Prober ---
	circuitBreakers := routing.NewCircuitBreakerRegistry(routing.DefaultFailureThreshold, routing.DefaultCooldownDuration)
	healthProber := routing.NewHealthProber(routing.DefaultProbeInterval, routing.DefaultProbeTimeout, circuitBreakers, nil)

	if providerRepo != nil {
		providers, pErr := providerRepo.ListAll(context.Background())
		if pErr == nil {
			for _, p := range providers {
				healthProber.RegisterProvider(p.ID, p.BaseURL)
			}
		}
	}

	// --- Dynamic Model Catalog Override (optional external JSON file) ---
	if catalogPath := os.Getenv("BG_MODEL_CATALOG_PATH"); catalogPath != "" {
		if err := provider.LoadCatalogFromFile(catalogPath); err != nil {
			log.Warn("could not load external model catalog; using shipped defaults", logger.String("path", catalogPath), logger.Err(err))
		} else {
			log.Info("external model catalog loaded", logger.String("path", catalogPath))
		}
	}

	// --- Provider Factory & Lazy-Load Registry ---
	providerFactory := provider.NewDefaultFactory(nil)
	providerRegistry := map[string]provider.Provider{}
	var providerMu sync.RWMutex

	// validateProviderConfig dry-runs the factory so misconfiguration surfaces
	// when a provider is created/updated instead of on the first request.
	validateProviderConfig := func(pType provider.ProviderType, cfg provider.Config) error {
		_, err := providerFactory.CreateProvider(pType, cfg)
		return err
	}

	// invalidateProviderCache drops a cached Provider instance so the next
	// lookup rebuilds it from DB (picks up base_url / api_key / metadata edits).
	invalidateProviderCache := func(providerID string) {
		providerMu.Lock()
		delete(providerRegistry, providerID)
		providerMu.Unlock()
	}
	if dbPool != nil {
		if err := provider.StartProviderWatcher(context.Background(), dbPool, invalidateProviderCache); err != nil {
			log.Warn("failed to start provider cache watcher", logger.Err(err))
		}
	}

	providerLookup := func(providerID string) (provider.Provider, error) {
		providerMu.RLock()
		p, ok := providerRegistry[providerID]
		providerMu.RUnlock()
		if ok {
			return p, nil
		}
		if providerRepo == nil {
			return nil, fmt.Errorf("provider lookup: no database available for provider %q", providerID)
		}
		pDomain, dbErr := providerRepo.GetByID(context.Background(), providerID)
		if dbErr != nil {
			return nil, fmt.Errorf("provider lookup: %w", dbErr)
		}
		apiKey, keyErr := providerRepo.GetDecryptedAPIKey(context.Background(), providerID)
		if keyErr != nil {
			return nil, fmt.Errorf("provider lookup credential: %w", keyErr)
		}
		inst, factErr := providerFactory.CreateProvider(
			provider.ProviderType(pDomain.Type),
			provider.Config{
				ID:       pDomain.ID,
				Name:     pDomain.Name,
				BaseURL:  pDomain.BaseURL,
				APIKey:   apiKey,
				Metadata: pDomain.Metadata,
			},
		)
		if factErr != nil {
			return nil, fmt.Errorf("provider factory: %w", factErr)
		}
		providerMu.Lock()
		providerRegistry[providerID] = inst
		providerMu.Unlock()
		return inst, nil
	}

	// --- Routing Resolver (seeded from DB at startup) ---
	resolver := routing.NewMemoryResolver()
	if routingRepo != nil {
		resolvedMap, loadErr := routingRepo.LoadResolvedRulesForOrg(context.Background(), "*")
		if loadErr != nil {
			log.Warn("could not load routing rules from DB at startup", logger.Err(loadErr))
		} else {
			for _, route := range resolvedMap {
				resolver.RegisterResolvedRoute(route)
			}
			log.Info("routing rules loaded from database", logger.Int("count", len(resolvedMap)))
		}

		// Real-time routing rule watcher via PG LISTEN/NOTIFY (~10ms reload)
		if err := routing.StartRoutingWatcher(context.Background(), dbPool, routingRepo, resolver); err != nil {
			log.Warn("could not start real-time routing watcher", logger.Err(err))
		}
	}

	// --- Model price cache (per-1M-token) for usage cost estimation ---
	type modelPriceEntry struct {
		inputPrice  float64
		outputPrice float64
		cachedAt    time.Time
	}
	const priceCacheTTL = 5 * time.Minute
	modelPrices := make(map[string]modelPriceEntry)
	var modelPricesMu sync.RWMutex

	priceLookup := func(ctx context.Context, orgID, modelID string) (float64, float64, bool) {
		if modelID == "" {
			return 0, 0, false
		}
		cacheKey := orgID + "|" + modelID
		modelPricesMu.RLock()
		e, ok := modelPrices[cacheKey]
		modelPricesMu.RUnlock()
		if ok && time.Since(e.cachedAt) < priceCacheTTL {
			return e.inputPrice, e.outputPrice, true
		}

		// 1. Check custom DB overrides in model_prices table
		if modelpriceRepo != nil {
			inp, out, found, err := modelpriceRepo.GetPriceResolvingOrg(ctx, orgID, modelID)
			if err == nil && found {
				e = modelPriceEntry{inputPrice: inp, outputPrice: out, cachedAt: time.Now()}
				modelPricesMu.Lock()
				modelPrices[cacheKey] = e
				modelPricesMu.Unlock()
				return inp, out, true
			}
		}

		// 2. Check legacy modelRepo if available
		if modelRepo != nil {
			m, err := modelRepo.GetByID(ctx, modelID)
			if err == nil && m != nil && m.InputPrice != nil && m.OutputPrice != nil {
				e = modelPriceEntry{inputPrice: *m.InputPrice, outputPrice: *m.OutputPrice, cachedAt: time.Now()}
				modelPricesMu.Lock()
				modelPrices[cacheKey] = e
				modelPricesMu.Unlock()
				return e.inputPrice, e.outputPrice, true
			}
		}

		// 3. Fallback to shipped ProviderTemplates catalog defaults
		if inp, out, found := provider.LookupModelDefaultPrice(modelID); found {
			e = modelPriceEntry{inputPrice: inp, outputPrice: out, cachedAt: time.Now()}
			modelPricesMu.Lock()
			modelPrices[cacheKey] = e
			modelPricesMu.Unlock()
			return inp, out, true
		}

		return 0, 0, false
	}

	// --- Org budget cache (data-plane hot path) ---
	type budgetCacheEntry struct {
		budget    float64
		softRatio float64
		cachedAt  time.Time
	}
	const budgetCacheTTL = 30 * time.Second
	budgetCache := make(map[string]budgetCacheEntry)
	var budgetCacheMu sync.Mutex

	loadBudget := func(orgID string) (*float64, *float64, bool) {
		if budgetRepo == nil || orgID == "" || orgID == "*" {
			return nil, nil, false
		}
		budgetCacheMu.Lock()
		defer budgetCacheMu.Unlock()
		if e, ok := budgetCache[orgID]; ok && time.Since(e.cachedAt) < budgetCacheTTL {
			return &e.budget, &e.softRatio, true
		}
		b, err := budgetRepo.GetByOrgID(context.Background(), orgID)
		if err != nil || b == nil || b.Status != "active" {
			return nil, nil, false
		}
		e := budgetCacheEntry{budget: b.MonthlyLimit, softRatio: b.SoftRatio, cachedAt: time.Now()}
		budgetCache[orgID] = e
		return &e.budget, &e.softRatio, true
	}
	invalidateBudgetCache := func(orgID string) {
		budgetCacheMu.Lock()
		delete(budgetCache, orgID)
		budgetCacheMu.Unlock()
	}

	// --- Per-key / per-application budget caches (data-plane hot path) ---
	keyBudgetCache := make(map[string]budgetCacheEntry)
	var keyBudgetCacheMu sync.Mutex
	loadKeyBudget := func(keyID string) (float64, bool) {
		if apikeyRepo == nil || keyID == "" {
			return 0, false
		}
		keyBudgetCacheMu.Lock()
		defer keyBudgetCacheMu.Unlock()
		if e, ok := keyBudgetCache[keyID]; ok && time.Since(e.cachedAt) < budgetCacheTTL {
			return e.budget, true
		}
		k, err := apikeyRepo.GetByID(context.Background(), keyID)
		if err != nil || k == nil || k.MonthlyBudgetUSD == nil {
			return 0, false
		}
		e := budgetCacheEntry{budget: *k.MonthlyBudgetUSD, cachedAt: time.Now()}
		keyBudgetCache[keyID] = e
		return e.budget, true
	}

	appBudgetCache := make(map[string]budgetCacheEntry)
	var appBudgetCacheMu sync.Mutex
	loadAppBudget := func(appID string) (float64, bool) {
		if applicationRepo == nil || appID == "" {
			return 0, false
		}
		appBudgetCacheMu.Lock()
		defer appBudgetCacheMu.Unlock()
		if e, ok := appBudgetCache[appID]; ok && time.Since(e.cachedAt) < budgetCacheTTL {
			return e.budget, true
		}
		a, err := applicationRepo.GetByID(context.Background(), appID)
		if err != nil || a == nil || a.MonthlyBudgetUSD == nil {
			return 0, false
		}
		e := budgetCacheEntry{budget: *a.MonthlyBudgetUSD, cachedAt: time.Now()}
		appBudgetCache[appID] = e
		return e.budget, true
	}

	// --- Data Pipeline ---
	dataPipeline := pipeline.NewDataPipeline(nil, resolver, providerLookup, metrics, usageChan, circuitBreakers, priceLookup)

	// Load persisted guardrail rules into the in-memory engine so custom rules
	// survive restarts (previously they only lived until the process exited).
	if guardrailRepo != nil {
		if rules, loadErr := guardrailRepo.ListAll(context.Background()); loadErr == nil {
			for _, rule := range rules {
				if rule != nil && rule.Status == "active" {
					dataPipeline.GuardEngine().AddRule(rule)
				}
			}
			log.Info("guardrail rules loaded from database", logger.Int("count", len(rules)))
		} else {
			log.Warn("could not load guardrail rules from DB at startup", logger.Err(loadErr))
		}
		if dbPool != nil {
			if err := gwGuardrail.StartGuardrailWatcher(context.Background(), dbPool, guardrailRepo, dataPipeline.GuardEngine()); err != nil {
				log.Warn("failed to start guardrail watcher", logger.Err(err))
			}
		}
	}

	// Data retention / GDPR cleanup (BG_RETENTION_DAYS, 0 = disabled).
	if days, err := strconv.Atoi(os.Getenv("BG_RETENTION_DAYS")); err == nil && days > 0 {
		startRetentionJob(context.Background(), usageRepo, auditRepo, days, log)
	}

	// Prompt template injection (X-BettaGate-Prompt-ID header).
	if promptRepo != nil {
		dataPipeline.SetPromptResolver(func(ctx context.Context, promptID string) (*domainPrompt.Prompt, error) {
			return promptRepo.GetByID(ctx, promptID)
		})
	}

	// --- Auth Middleware ---
	var authMiddleware func(http.Handler) http.Handler
	if apikeyRepo != nil {
		authMiddleware = gwMiddleware.AuthMiddleware(apikeyRepo.GetByHash)
	} else {
		log.Warn("DEGRADED MODE: running WITHOUT API-key auth middleware (no database) — development only; never use in production")
		authMiddleware = func(next http.Handler) http.Handler { return next }
	}

	// --- Rate Limit, Distributed KeyLimits & Quota Spend Tracker ---
	var redisClient *redisclient.Client
	var rateLimiter gwMiddleware.RateLimiter = gwMiddleware.NewMemoryRateLimiter(600)
	redisAddr := os.Getenv("BG_REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = os.Getenv("BG_REDIS_URL")
	}
	if redisAddr == "" && cfg.Redis.URL != "" && cfg.Redis.URL != "redis://localhost:6379" {
		redisAddr = cfg.Redis.URL
	}
	if redisAddr != "" {
		redisClient = redisclient.NewClientWithConfig(redisAddr, cfg.Redis.Password, cfg.Redis.DB, cfg.Redis.PoolSize)
		if redisClient != nil {
			log.Info("using pooled Redis for distributed rate limiting, key limits, circuit state, spend counters & cache", logger.String("redis_addr", redisAddr))
			redisStore := routing.NewRedisDistributedStoreWithClient(redisClient, 600)
			rateLimiter = redisStore
			// Share circuit state across gateway replicas (graceful in-memory
			// fallback when Redis is unavailable).
			circuitBreakers.SetStateStore(redisStore)
			// Share provider health across replicas.
			healthProber.SetHealthStore(redisStore)
			dataPipeline.SetHealthStore(redisStore)
		}
	}
	keyLimits := gwMiddleware.NewKeyLimitsWithRedis(redisClient)
	spendTracker := gwMiddleware.NewSpendTracker(redisClient, 30*time.Second)

	// --- Response cache (exact-match always; semantic optional) ---
	if os.Getenv("BG_CACHE_ENABLED") == "true" {
		ttl := cache.DefaultTTL
		if v := os.Getenv("BG_CACHE_TTL"); v != "" {
			if d, parseErr := time.ParseDuration(v); parseErr == nil {
				ttl = d
			}
		}
		threshold := cache.DefaultThreshold
		if v := os.Getenv("BG_CACHE_SIMILARITY_THRESHOLD"); v != "" {
			if f, parseErr := strconv.ParseFloat(v, 64); parseErr == nil {
				threshold = f
			}
		}

		// Deterministic exact-match layer: no embedding required.
		exactCache := cache.NewExactCache(cache.DefaultMaxEntries)
		dataPipeline.SetExactCache(exactCache, ttl)

		embedModel := os.Getenv("BG_CACHE_EMBEDDING_MODEL")
		embedBase := os.Getenv("BG_CACHE_EMBEDDING_BASE_URL")
		embedKey := os.Getenv("BG_CACHE_EMBEDDING_API_KEY")
		if embedModel != "" && embedBase != "" && embedKey != "" {
			embedClient := openai.NewClient("cache-embedder", "CacheEmbedder", embedBase, embedKey, provider.GetSharedHTTPClient())
			embedder := cache.EmbedderFunc(func(ctx context.Context, text string) ([]float32, error) {
				resp, err := embedClient.Embeddings(ctx, &provider.EmbeddingRequest{Model: embedModel, Input: []string{text}})
				if err != nil {
					return nil, err
				}
				if len(resp.Data) == 0 || len(resp.Data[0].Embedding) == 0 {
					return nil, fmt.Errorf("cache: empty embedding response")
				}
				vec := make([]float32, len(resp.Data[0].Embedding))
				for i, v := range resp.Data[0].Embedding {
					vec[i] = float32(v)
				}
				return vec, nil
			})

			var cacheStore cache.Store = cache.NewMemoryStore(cache.DefaultMaxEntries)
			cacheStoreKind := "memory"
			if redisClient != nil {
				cacheStore = cache.NewRedisStoreWithClient(redisClient, cache.DefaultMaxEntries)
				cacheStoreKind = "redis"
			}

			dataPipeline.SetCache(cache.NewSemanticCache(embedder, cacheStore, threshold, ttl))
			log.Info("semantic cache enabled",
				logger.String("embedding_model", embedModel),
				logger.Float64("similarity_threshold", threshold),
				logger.String("store", cacheStoreKind),
			)
		} else {
			log.Info("exact-match cache enabled; semantic cache disabled (BG_CACHE_EMBEDDING_MODEL/BASE_URL/API_KEY not configured)")
		}
	}

	quotaMiddleware := gwMiddleware.QuotaMiddleware(func(ctx context.Context, keyID, appID, projectID, orgID string) (*gwMiddleware.QuotaSnapshot, error) {
		now := time.Now()
		startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Nanosecond)

		snap := &gwMiddleware.QuotaSnapshot{}

		if keyID != "" {
			if budget, ok := loadKeyBudget(keyID); ok && budget > 0 {
				level := &gwMiddleware.QuotaLevel{Budget: budget, Set: true}
				if usageRepo != nil {
					if spend, err := spendTracker.GetSpend(ctx, "key", keyID, func(c context.Context) (float64, error) {
						s, e := usageRepo.GetKeySummary(c, keyID, startOfMonth, endOfMonth)
						if e != nil || s == nil {
							return 0, e
						}
						return s.TotalCost, nil
					}); err == nil {
						level.Spend = spend
					}
				}
				snap.Key = level
			}
		}

		if appID != "" {
			if budget, ok := loadAppBudget(appID); ok && budget > 0 {
				level := &gwMiddleware.QuotaLevel{Budget: budget, Set: true}
				if usageRepo != nil {
					if spend, err := spendTracker.GetSpend(ctx, "app", appID, func(c context.Context) (float64, error) {
						s, e := usageRepo.GetAppSummary(c, appID, startOfMonth, endOfMonth)
						if e != nil || s == nil {
							return 0, e
						}
						return s.TotalCost, nil
					}); err == nil {
						level.Spend = spend
					}
				}
				snap.App = level
			}
		}

		if monthlyBudget, softRatio, ok := loadBudget(orgID); ok {
			level := &gwMiddleware.QuotaLevel{Budget: *monthlyBudget, Set: true}
			if usageRepo != nil {
				if spend, err := spendTracker.GetSpend(ctx, "org", orgID, func(c context.Context) (float64, error) {
					s, e := usageRepo.GetSummary(c, orgID, startOfMonth, endOfMonth)
					if e != nil || s == nil {
						return 0, e
					}
					return s.TotalCost, nil
				}); err == nil {
					level.Spend = spend
				}
			}
			snap.Org = level
			snap.SoftRatio = *softRatio
		}

		if snap.Key == nil && snap.App == nil && snap.Project == nil && snap.Org == nil {
			return nil, nil
		}
		return snap, nil
	})

	// --- Data Plane Router (:8080) ---
	dataRouter := chi.NewRouter()
	dataRouter.Use(chiMiddleware.RequestID)
	dataRouter.Use(gwMiddleware.RequestIDMiddleware)
	dataRouter.Use(gwMiddleware.TimeoutMiddleware(120 * time.Second))
	dataRouter.Use(authMiddleware)
	dataRouter.Use(gwMiddleware.WithBlockObserver(func(r *http.Request, reason string) {
		metrics.RecordBlocked(reason, "gateway")
		orgID := gwMiddleware.OrgIDFromContext(r.Context())
		if orgID == "" {
			return
		}
		var appID, keyID *string
		if v := gwMiddleware.AppIDFromContext(r.Context()); v != "" {
			appID = &v
		}
		if v := gwMiddleware.APIKeyIDFromContext(r.Context()); v != "" {
			keyID = &v
		}
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = chiMiddleware.GetReqID(r.Context())
		}
		code := reason
		select {
		case usageChan <- &domainUsage.UsageEvent{
			RequestID:      reqID,
			OrgID:          orgID,
			APIKeyID:       keyID,
			AppID:          appID,
			UsageAvailable: false,
			ErrorCode:      &code,
			Status:         "blocked",
			Currency:       "USD",
			CreatedAt:      time.Now(),
		}:
		default:
		}
	}))
	dataRouter.Use(gwMiddleware.RateLimitMiddleware(rateLimiter))
	dataRouter.Use(gwMiddleware.KeyLimitsMiddleware(keyLimits))
	dataRouter.Use(quotaMiddleware)

	chatHandler := &gwHandler.PipelineChatHandler{
		Pipeline: dataPipeline,
		Log:      log,
	}
	mediaHandler := &gwHandler.MediaHandler{Pipeline: dataPipeline}
	rawHandler := &gwHandler.RawHandler{Pipeline: dataPipeline}
	dataRouter.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"service":"BettaGate Enterprise AI Gateway Data Plane","status":"ok","version":"0.1.0"}`))
	})
	dataRouter.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status, dbStatus := "ok", "connected"
		if dbPool == nil {
			status, dbStatus = "degraded", "unavailable"
		}
		_, _ = fmt.Fprintf(w, `{"status":%q,"version":"0.1.0","database":%q}`, status, dbStatus)
	})
	dataRouter.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if dbPool == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not_ready","database":"unavailable"}`))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := dbPool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not_ready","database":"ping_failed"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"ready","database":"connected"}`))
	})
	dataRouter.Post("/v1/chat/completions", chatHandler.ChatCompletions)
	dataRouter.Post("/v1/embeddings", chatHandler.Embeddings)
	dataRouter.Post("/v1/rerank", chatHandler.Rerank)
	dataRouter.Post("/v1/images/generations", mediaHandler.ImageGeneration)
	dataRouter.Post("/v1/audio/speech", mediaHandler.Speech)
	dataRouter.Post("/v1/audio/transcriptions", mediaHandler.Transcription)
	dataRouter.Post("/v1/messages", rawHandler.Messages)
	dataRouter.Post("/v1/messages/count_tokens", rawHandler.CountTokens)
	dataRouter.Post("/v1/responses", rawHandler.Responses)
	dataRouter.Get("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		orgID := gwMiddleware.OrgIDFromContext(r.Context())
		if orgID == "" {
			orgID = "*"
		}
		// Org-specific rules take precedence; merge with global wildcard rules.
		models := resolver.ListMatchModels(orgID)
		if models == nil {
			models = []routing.ModelAlias{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   models,
		})
	})

	// --- Admin Control Plane Router (:8081) ---
	adminRouter := chi.NewRouter()
	adminRouter.Use(chiMiddleware.RequestID)
	adminRouter.Use(chiMiddleware.Recoverer)

	// Secure CORS for admin dashboard
	adminRouter.Use(func(next http.Handler) http.Handler {
		allowedOrigin := cfg.Web.URL
		if allowedOrigin == "" {
			allowedOrigin = "http://localhost:3000"
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" {
				// In production, strictly match the configured Web URL.
				// In development, we allow localhost origins for easier debugging.
				isAllowed := origin == allowedOrigin
				if cfg.App.Env == "development" {
					isAllowed = isAllowed || origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000"
				}

				if isAllowed {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, Cookie")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	adminRouter.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status, dbStatus := "ok", "connected"
		if dbPool == nil {
			status, dbStatus = "degraded", "unavailable"
		}
		_, _ = fmt.Fprintf(w, `{"status":%q,"version":"0.1.0","database":%q}`, status, dbStatus)
	})
	adminRouter.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if dbPool == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not_ready","database":"unavailable"}`))
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := dbPool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"not_ready","database":"ping_failed"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status":"ready","database":"connected"}`))
	})
	adminRouter.Get("/metrics", metrics.HTTPHandler())

	ssoH := serverHandler.NewSSOHandler(userRepo, cfg.Security.MasterSecret)

	// --- Control-plane admin auth (AGENTS.md §2.5: Security Is a Feature) ---
	// Management routes (providers, api-keys, routing, models, guardrails,
	// webhooks, usage) require either a valid SSO session cookie (web dashboard)
	// or an Authorization: Bearer <BG_ADMIN_TOKEN> (CLI / automation).
	// Public SSO routes (login/callback/providers/me/logout) stay open.
	adminToken := os.Getenv("BG_ADMIN_TOKEN")
	devBypass := cfg.App.Env == "development" && adminToken == ""
	if devBypass {
		log.Warn("admin API auth bypass is ENABLED (development mode, no BG_ADMIN_TOKEN set) — do NOT use in production",
			logger.String("env", cfg.App.Env))
	}
	adminAuth := gwMiddleware.AdminAuthMiddleware(gwMiddleware.AdminAuthConfig{
		MasterSecret: cfg.Security.MasterSecret,
		AdminToken:   adminToken,
		DevBypass:    devBypass,
		OrgLookup: func(ctx context.Context, userID string) ([]gwMiddleware.OrgMembership, error) {
			if userRepo == nil {
				return nil, nil
			}
			members, err := userRepo.ListOrgMemberships(ctx, userID)
			if err != nil {
				return nil, err
			}
			out := make([]gwMiddleware.OrgMembership, 0, len(members))
			for _, m := range members {
				out = append(out, gwMiddleware.OrgMembership{OrgID: m.OrgID, Role: m.Role})
			}
			return out, nil
		},
	})

	ssoH.SetAdminToken(adminToken)
	ssoH.SetAllowMock(cfg.App.Env == "development" || os.Getenv("BG_ALLOW_MOCK_SSO") == "true")

	adminRouter.Route("/api/v1", func(r chi.Router) {
		// Public auth routes — no auth required.
		r.Get("/auth/providers", ssoH.ListProviders)
		r.Get("/auth/login/{provider}", ssoH.Login)
		r.Get("/auth/callback/{provider}", ssoH.Callback)
		r.Post("/auth/token-login", ssoH.TokenLogin)
		r.Get("/auth/me", ssoH.Me)
		r.Post("/auth/logout", ssoH.Logout)

		if dbPool != nil {
			providerH := serverHandler.NewProviderHandler(providerRepo, invalidateProviderCache)
			providerH.SetAutoRouting(routingRepo, modelRepo, resolver)
			providerH.SetValidator(validateProviderConfig)
			providerH.SetProviderLookup(providerLookup)
			apikeyH := serverHandler.NewAPIKeyHandler(apikeyRepo)
			apikeyH.SetProjectRepository(projectRepo)
			apikeyH.SetDefaultApplicationResolver(func(ctx context.Context, orgID string) (*string, error) {
				return ensureDefaultApplication(ctx, applicationRepo, orgID)
			})
			routingH := serverHandler.NewRoutingHandler(routingRepo, resolver)
			usageH := serverHandler.NewUsageHandler(usageRepo)
			modelH := serverHandler.NewModelHandler(modelRepo)
			orgH := serverHandler.NewOrganizationHandler(repos.Organization)
			appH := serverHandler.NewApplicationHandler(applicationRepo)
			memberH := serverHandler.NewMemberHandler(userRepo, func(ctx context.Context, userID, orgID string) (bool, error) {
				if userRepo == nil {
					return false, nil
				}
				return userRepo.IsOrgAdmin(ctx, userID, orgID)
			})

			guardrailH := serverHandler.NewGuardrailHandler(guardrailRepo, dataPipeline.GuardEngine())
			webhookH := serverHandler.NewWebhookHandler(webhookRepo, webhookDispatcher)
			budgetH := serverHandler.NewBudgetHandler(budgetRepo, invalidateBudgetCache)
			auditH := serverHandler.NewAuditHandler(auditRepo, requestAuditRepo)
			promptH := serverHandler.NewPromptHandler(promptRepo)
			projectH := serverHandler.NewProjectHandler(projectRepo)
			modelpriceH := serverHandler.NewModelPriceHandler(modelpriceRepo)

			// Protected management routes.
			r.Group(func(r chi.Router) {
				r.Use(adminAuth)
				r.Use(gwMiddleware.RequireAdminMutation)
				r.Use(gwMiddleware.AuditMiddleware(func(ctx context.Context, evt *gwMiddleware.AuditEvent) {
					if auditRepo == nil {
						return
					}
					go func() {
						c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						_ = auditRepo.Insert(c, &domainAudit.AdminEvent{
							ActorUserID:  evt.ActorUserID,
							ActorRole:    evt.ActorRole,
							Action:       evt.Action,
							ResourceType: evt.ResourceType,
							ResourceID:   evt.ResourceID,
							Detail:       evt.Detail,
							CreatedAt:    time.Now(),
						})
					}()
				}))

				r.Get("/organizations", orgH.List)
				r.Get("/organizations/{id}", orgH.GetByID)
				r.Post("/organizations", orgH.Create)
				r.Put("/organizations/{id}", orgH.Update)
				r.Delete("/organizations/{id}", orgH.Delete)

				r.Get("/organizations/{id}/members", memberH.List)
				r.Post("/organizations/{id}/members", memberH.Add)
				r.Put("/organizations/{id}/members/{userID}", memberH.UpdateRole)
				r.Delete("/organizations/{id}/members/{userID}", memberH.Remove)

				r.Get("/applications", appH.List)
				r.Get("/applications/{id}", appH.GetByID)
				r.Post("/applications", appH.Create)
				r.Put("/applications/{id}", appH.Update)
				r.Delete("/applications/{id}", appH.Delete)

				r.Post("/providers", providerH.Create)
				r.Get("/providers", providerH.List)
				r.Get("/providers/templates", providerH.ListTemplates)
				r.Get("/providers/{id}/models/discover", providerH.DiscoverModels)
				r.Post("/providers/{id}/models/discover", providerH.DiscoverModels)
				r.Post("/providers/{id}/models/sync", providerH.SyncModels)
				r.Put("/providers/{id}", providerH.Update)
				r.Delete("/providers/{id}", providerH.Delete)

				r.Post("/api-keys", apikeyH.Create)
				r.Get("/api-keys", apikeyH.List)
				r.Put("/api-keys/{id}", apikeyH.Update)
				r.Delete("/api-keys", apikeyH.Revoke)
				r.Post("/api-keys/revoke", apikeyH.Revoke)

				r.Post("/routing/rules", routingH.Create)
				r.Get("/routing/rules", routingH.List)
				r.Get("/routing/rules/{id}", routingH.GetByID)
				r.Put("/routing/rules/{id}", routingH.Update)
				r.Delete("/routing/rules/{id}", routingH.Delete)

				r.Post("/models", modelH.Create)
				r.Get("/models", modelH.List)
				r.Delete("/models/{id}", modelH.Delete)

				r.Post("/guardrails", guardrailH.Create)
				r.Get("/guardrails", guardrailH.List)
				r.Delete("/guardrails/{id}", guardrailH.Delete)

				r.Post("/webhooks", webhookH.Create)
				r.Get("/webhooks", webhookH.List)
				r.Delete("/webhooks/{id}", webhookH.Delete)
				r.Post("/webhooks/test", webhookH.Test)

				r.Get("/usage/summary", usageH.GetSummary)
				r.Get("/usage/requests", usageH.GetEvents)
				r.Get("/usage/events/export", usageH.ExportEventsCSV)
				r.Get("/usage/apps", usageH.GetAppBreakdown)
				r.Get("/usage/apps/export", usageH.ExportAppsCSV)
				r.Get("/usage/timeseries", usageH.GetTimeseries)
				r.Get("/usage/projects", usageH.GetProjectBreakdown)
				r.Get("/usage/projects/export", usageH.ExportProjectBreakdown)
				r.Get("/usage/users", usageH.GetUserBreakdown)
				r.Get("/usage/users/export", usageH.ExportUserBreakdown)
				r.Get("/usage/interceptions", usageH.GetInterceptionSummary)

				r.Get("/budgets", budgetH.Get)
				r.Put("/budgets", budgetH.Upsert)
				r.Delete("/budgets", budgetH.Delete)

				r.Get("/audit/events", auditH.List)
				r.Get("/audit/export", auditH.Export)
				r.Get("/audit/requests", auditH.ListRequests)

				r.Get("/prompts", promptH.List)
				r.Post("/prompts", promptH.Create)
				r.Get("/prompts/{id}", promptH.GetByID)
				r.Put("/prompts/{id}", promptH.Update)
				r.Delete("/prompts/{id}", promptH.Delete)
				r.Get("/prompts/{id}/versions", promptH.ListVersions)
				r.Post("/prompts/{id}/versions", promptH.AddVersion)
				r.Get("/prompts/{id}/versions/{version}", promptH.GetVersion)

				r.Get("/projects", projectH.List)
				r.Post("/projects", projectH.Create)
				r.Get("/projects/{id}", projectH.GetByID)
				r.Put("/projects/{id}", projectH.Update)
				r.Delete("/projects/{id}", projectH.Delete)
				r.Get("/projects/{id}/members", projectH.ListMembers)
				r.Post("/projects/{id}/members", projectH.AddMember)
				r.Delete("/projects/{id}/members/{userID}", projectH.RemoveMember)

				r.Get("/model-prices", modelpriceH.List)
				r.Put("/model-prices/{model_id}", modelpriceH.Upsert)
				r.Post("/model-prices", modelpriceH.Upsert)
				r.Post("/model-prices/sync", modelpriceH.SyncDefaults)
				r.Delete("/model-prices/{model_id}", modelpriceH.Delete)
			})
		}
	})

	dataAddr := cfg.Server.GatewayAddr
	if dataAddr == "" {
		dataAddr = ":8080"
	}
	adminAddr := cfg.Server.AdminAddr
	if adminAddr == "" {
		adminAddr = ":8081"
	}

	app := &App{
		cfg:          cfg,
		log:          log,
		metrics:      metrics,
		usageChan:    usageChan,
		dbPool:       dbPool,
		redisClient:  redisClient,
		healthProber: healthProber,
		dataServer: &http.Server{
			Addr:         dataAddr,
			Handler:      dataRouter,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 300 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
		adminServer: &http.Server{
			Addr:         adminAddr,
			Handler:      adminRouter,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
	}

	// --- Start Async Usage Event & Request Audit Consumer Worker ---
	app.workerWG.Add(1)
	go func() {
		defer app.workerWG.Done()
		auditPayload := os.Getenv("BG_AUDIT_PAYLOAD") == "true"
		for ev := range usageChan {
			if ev == nil {
				continue
			}
			if usageRepo != nil {
				if err := usageRepo.Insert(context.Background(), ev); err != nil {
					log.Warn("async record usage event failed", logger.Err(err))
				}
			}
			if ev.EstimatedCost != nil && *ev.EstimatedCost > 0 {
				spendTracker.AddSpend(context.Background(), "org", ev.OrgID, *ev.EstimatedCost)
				if ev.AppID != nil {
					spendTracker.AddSpend(context.Background(), "app", *ev.AppID, *ev.EstimatedCost)
				}
				if ev.APIKeyID != nil {
					spendTracker.AddSpend(context.Background(), "key", *ev.APIKeyID, *ev.EstimatedCost)
				}
			}
			if auditPayload && requestAuditRepo != nil {
				promptText, _ := ev.Metadata["anonymized_prompt"].(string)
				respText, _ := ev.Metadata["anonymized_response"].(string)
				if promptText != "" || respText != "" || ev.Status != "success" {
					appID := ""
					if ev.AppID != nil {
						appID = *ev.AppID
					}
					keyID := ""
					if ev.APIKeyID != nil {
						keyID = *ev.APIKeyID
					}
					modelID := ""
					if ev.ModelID != nil {
						modelID = *ev.ModelID
					}
					provID := ""
					if ev.ProviderID != nil {
						provID = *ev.ProviderID
					}
					latency := int64(0)
					if ev.LatencyMs != nil {
						latency = *ev.LatencyMs
					}
					statusCode := 200
					if ev.Status != "success" {
						statusCode = 500
					}

					_ = requestAuditRepo.Insert(context.Background(), &domainAudit.RequestAuditLog{
						RequestID:          ev.RequestID,
						OrgID:              ev.OrgID,
						AppID:              appID,
						APIKeyID:           keyID,
						Model:              modelID,
						UpstreamModel:      modelID,
						ProviderID:         provID,
						StatusCode:         statusCode,
						PromptTokens:       ev.InputTokens,
						CompletionTokens:   ev.OutputTokens,
						LatencyMS:          latency,
						AnonymizedPrompt:   promptText,
						AnonymizedResponse: respText,
					})
				}
			}
		}
	}()

	return app, nil
}

// Run starts both servers and blocks until a termination signal.
func (a *App) Run() error {
	shutdownTracer := observability.InitTracer(context.Background())
	defer shutdownTracer()

	a.log.Info("bettagate enterprise AI gateway started",
		logger.String("gateway_addr", a.cfg.Server.GatewayAddr),
		logger.String("admin_addr", a.cfg.Server.AdminAddr),
		logger.String("env", a.cfg.App.Env),
		logger.String("version", a.cfg.App.Version),
	)

	// Start background health prober
	if a.healthProber != nil {
		a.healthProber.Start(context.Background())
	}

	errChan := make(chan error, 2)
	go func() {
		if err := a.dataServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("data server: %w", err)
		}
	}()
	go func() {
		if err := a.adminServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- fmt.Errorf("admin server: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return err
	case sig := <-quit:
		a.log.Info("shutting down gracefully", logger.String("signal", sig.String()))
		if a.healthProber != nil {
			a.healthProber.Stop()
		}
		ctx, cancel := context.WithTimeout(context.Background(), a.cfg.Server.ShutdownTimeout)
		defer cancel()
		_ = a.dataServer.Shutdown(ctx)
		_ = a.adminServer.Shutdown(ctx)

		// Close the usage channel and wait for the worker to finish processing.
		close(a.usageChan)
		a.workerWG.Wait()

		if a.dbPool != nil {
			a.dbPool.Close()
		}
		if a.redisClient != nil {
			_ = a.redisClient.Close()
		}
		return nil
	}
}

const defaultApplicationName = "Default Application"

// ensureDefaultApplication returns the organization's default application,
// creating it lazily on first use. Every API key is attached to an application
// (explicit or default) so usage attribution never has an empty
// application_id.
func ensureDefaultApplication(ctx context.Context, appRepo *repoPostgres.ApplicationRepository, orgID string) (*string, error) {
	if appRepo == nil || orgID == "" {
		return nil, nil
	}
	apps, err := appRepo.ListByOrgID(ctx, orgID)
	if err == nil {
		for _, a := range apps {
			if a.Name == defaultApplicationName {
				return &a.ID, nil
			}
		}
	}
	app := &domainApp.Application{OrgID: orgID, Name: defaultApplicationName, Status: "active"}
	if err := appRepo.Create(ctx, app); err != nil {
		return nil, fmt.Errorf("app: create default application failed: %w", err)
	}
	return &app.ID, nil
}
