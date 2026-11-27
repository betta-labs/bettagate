package plugin

import (
	"context"
	"net/http"

	domainGuard "github.com/betta-labs/bettagate/internal/domain/guardrail"
	"github.com/betta-labs/bettagate/internal/gateway/guardrail"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
)

type GuardrailPlugin struct {
	BasePlugin
	engine guardrail.Engine
}

func NewGuardrailPlugin(engine guardrail.Engine) *GuardrailPlugin {
	if engine == nil {
		engine = guardrail.NewEngine()
	}
	return &GuardrailPlugin{engine: engine}
}

func (g *GuardrailPlugin) Name() string {
	return "guardrail"
}

func (g *GuardrailPlugin) OnRequest(ctx context.Context, pCtx *PluginContext, req *provider.ChatRequest) error {
	if g.engine == nil || req == nil || len(req.Messages) == 0 {
		return nil
	}

	for i, msg := range req.Messages {
		content := msg.Content
		if content == "" && len(msg.Parts) > 0 {
			for _, p := range msg.Parts {
				if p.Type == "text" && p.Text != "" {
					content += " " + p.Text
				}
			}
		}

		evalRes, err := g.engine.Evaluate(ctx, content)
		if err != nil {
			continue
		}
		if evalRes != nil {
			if evalRes.Action == domainGuard.ActionBlock {
				return normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "guardrail_blocked", evalRes.ViolationReason, nil)
			}
			if evalRes.Action == domainGuard.ActionSanitize && evalRes.SanitizedText != "" {
				req.Messages[i].Content = evalRes.SanitizedText
			}
		}
	}

	return nil
}
