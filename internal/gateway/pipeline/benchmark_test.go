package pipeline

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/domain/apikey"
	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	"github.com/betta-labs/bettagate/internal/gateway/middleware"
	"github.com/betta-labs/bettagate/internal/observability"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/mock"
	"github.com/betta-labs/bettagate/internal/routing"
	"github.com/betta-labs/bettagate/pkg/pii"
)

// BenchmarkDataPipeline_NonStreaming benchmarks the total overhead of BettaGate's
// data plane pipeline (auth context -> routing -> plugins -> mock provider).
func BenchmarkDataPipeline_NonStreaming(b *testing.B) {
	piiEngine := pii.NewNativeEngine()
	resolver := routing.NewMemoryResolver()
	resolver.RegisterRule(&domainRouting.Rule{
		OrgID:      "org-bench",
		MatchModel: "gpt-4o",
		Strategy:   domainRouting.StrategyExplicit,
	}, []routing.RouteTarget{
		{ProviderID: "prov-mock-1", ModelID: "m1", UpstreamModel: "gpt-4o", Priority: 1, Weight: 100},
	})

	mockProv := mock.New("MockBenchmark")
	providerLookup := func(providerID string) (provider.Provider, error) {
		if providerID == "prov-mock-1" {
			return mockProv, nil
		}
		return nil, nil
	}

	metrics := observability.NewMetrics()
	usageChan := make(chan *domainUsage.UsageEvent, 100000)

	pipeline := NewDataPipeline(piiEngine, resolver, providerLookup, metrics, usageChan, nil, nil)
	pCtx := &PipelineContext{
		OrgID:     "org-bench",
		RequestID: "req-bench-001",
	}

	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Hello from BettaGate performance benchmark."},
		},
	}

	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		resp, err := pipeline.ExecuteChat(ctx, pCtx, req)
		if err != nil {
			b.Fatalf("ExecuteChat failed: %v", err)
		}
		if resp == nil {
			b.Fatal("Expected non-nil response")
		}
		// Drain usageChan to avoid memory growth during benchmark
		select {
		case <-usageChan:
		default:
		}
	}
}

// BenchmarkPIIEngine_ISO7064_Luhn_Validation benchmarks the algorithmic PII engine.
func BenchmarkPIIEngine_ISO7064_Luhn_Validation(b *testing.B) {
	engine := pii.NewNativeEngine()
	text := "测试身份证 110101199003072345，银行卡 6222021234567890123，邮箱 dev@example.com，手机 13800138000。"

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		session := pii.NewSession()
		res, err := engine.Process(text, session, pii.ActionAnonymize)
		if err != nil || res == nil || len(res.Detections) == 0 {
			b.Fatal("Expected detected PII entities")
		}
	}
}

// BenchmarkKeyLimits_Middleware benchmarks KeyLimits middleware execution under concurrent load.
func BenchmarkKeyLimits_Middleware(b *testing.B) {
	kl := middleware.NewKeyLimits()
	mw := middleware.KeyLimitsMiddleware(kl)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		middleware.RecordTokens(r.Context(), 120)
		w.WriteHeader(http.StatusOK)
	})
	handler := mw(next)

	rpm := 1000000
	tpm := 10000000
	maxConc := 10000
	key := &apikey.APIKey{
		ID:             "bench-key",
		RPMLimit:       &rpm,
		TPMLimit:       &tpm,
		MaxConcurrency: &maxConc,
	}

	b.ReportAllocs()
	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			ctx := middleware.WithAPIKey(context.Background(), key)
			req := httptest.NewRequest("POST", "/v1/chat/completions", nil).WithContext(ctx)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
		}
	})
}
