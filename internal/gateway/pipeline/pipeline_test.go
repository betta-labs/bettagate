package pipeline

import (
	"context"
	"strings"
	"testing"
	"time"

	domainRouting "github.com/betta-labs/bettagate/internal/domain/routing"
	domainUsage "github.com/betta-labs/bettagate/internal/domain/usage"
	"github.com/betta-labs/bettagate/internal/observability"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/internal/provider/mock"
	"github.com/betta-labs/bettagate/internal/routing"
	"github.com/betta-labs/bettagate/pkg/pii"
)

func TestDataPipelineEndToEnd(t *testing.T) {
	// Setup PII Engine
	piiEngine := pii.NewNativeEngine()

	// Setup Resolver
	resolver := routing.NewMemoryResolver()
	resolver.RegisterRule(&domainRouting.Rule{
		OrgID:      "org-corp-1",
		MatchModel: "gpt-4o",
		Strategy:   domainRouting.StrategyExplicit,
	}, []routing.RouteTarget{
		{ProviderID: "prov-mock-1", ModelID: "m1", UpstreamModel: "gpt-4o-2024-08-06", Priority: 1, Weight: 100},
	})

	// Setup Provider Lookup
	mockProv := mock.New("MockOpenAI")
	providerLookup := func(providerID string) (provider.Provider, error) {
		if providerID == "prov-mock-1" {
			return mockProv, nil
		}
		return nil, nil
	}

	// Setup Metrics & Usage Channel
	metrics := observability.NewMetrics()
	usageChan := make(chan *domainUsage.UsageEvent, 10)

	pipeline := NewDataPipeline(piiEngine, resolver, providerLookup, metrics, usageChan, nil)

	pCtx := &PipelineContext{
		OrgID:     "org-corp-1",
		RequestID: "req-e2e-001",
	}

	req := &provider.ChatRequest{
		Model: "gpt-4o",
		Messages: []provider.ChatMessage{
			{Role: "user", Content: "Please email alice@company.com with phone 13812345678."},
		},
	}

	resp, err := pipeline.ExecuteChat(context.Background(), pCtx, req)
	if err != nil {
		t.Fatalf("pipeline execution failed: %v", err)
	}

	if resp == nil || len(resp.Choices) == 0 {
		t.Fatalf("expected valid response, got empty")
	}

	// Verify response content
	content := resp.Choices[0].Message.Content
	if !strings.Contains(content, "mock reply") {
		t.Errorf("expected mock reply content, got: %s", content)
	}

	// Verify Usage Event emitted over channel
	select {
	case evt := <-usageChan:
		if evt.RequestID != "req-e2e-001" {
			t.Errorf("expected RequestID req-e2e-001, got %s", evt.RequestID)
		}
		if evt.OrgID != "org-corp-1" {
			t.Errorf("expected OrgID org-corp-1, got %s", evt.OrgID)
		}
		if evt.TotalTokens <= 0 {
			t.Errorf("expected positive TotalTokens, got %d", evt.TotalTokens)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timeout waiting for usage event emission")
	}

	// Verify metrics output
	text := metrics.RenderPrometheusText()
	if !strings.Contains(text, "gateway_requests_total") {
		t.Errorf("expected gateway_requests_total metric, got: %s", text)
	}
}
