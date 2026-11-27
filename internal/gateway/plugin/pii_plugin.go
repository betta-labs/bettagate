package plugin

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/pkg/pii"
)

type PIIPlugin struct {
	BasePlugin
	engine pii.Engine
}

func NewPIIPlugin(engine pii.Engine) *PIIPlugin {
	if engine == nil {
		engine = pii.NewNativeEngine()
	}
	return &PIIPlugin{engine: engine}
}

func (p *PIIPlugin) Name() string {
	return "pii"
}

func (p *PIIPlugin) OnRequest(ctx context.Context, pCtx *PluginContext, req *provider.ChatRequest) error {
	if req == nil || len(req.Messages) == 0 {
		return nil
	}

	action := pCtx.PIIAction
	if action == "" {
		action = pii.ActionAnonymize
	}

	// Check header override if present
	if pCtx.Headers != nil {
		if headerAction, ok := pCtx.Headers["x-betta-pii-action"]; ok && headerAction != "" {
			switch strings.ToLower(strings.TrimSpace(headerAction)) {
			case "mask":
				action = pii.ActionMask
			case "redact":
				action = pii.ActionRedact
			case "hash":
				action = pii.ActionHash
			case "block":
				action = pii.ActionBlock
			case "audit_only", "audit":
				action = pii.ActionAuditOnly
			case "anonymize", "anon":
				action = pii.ActionAnonymize
			case "off", "disable", "disabled":
				return nil
			}
		}
	}

	pCtx.PIIAction = action
	sessions := make([]*pii.Session, len(req.Messages))

	for i, msg := range req.Messages {
		if msg.Content == "" && len(msg.Parts) > 0 {
			var sb strings.Builder
			for _, part := range msg.Parts {
				if part.Type == "text" && part.Text != "" {
					if sb.Len() > 0 {
						sb.WriteString("\n")
					}
					sb.WriteString(part.Text)
				}
			}
			msg.Content = sb.String()
		}

		session := pii.NewSession()
		res, err := p.engine.Process(msg.Content, session, action)
		if err != nil {
			return fmt.Errorf("pii plugin: failed to process message: %w", err)
		}

		if res.Blocked {
			return normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "pii_violation", res.BlockReason, nil)
		}

		if len(res.Detections) > 0 {
			pCtx.Detections = append(pCtx.Detections, res.Detections...)
		}

		if len(msg.Parts) > 0 {
			for j := range msg.Parts {
				if msg.Parts[j].Type == "text" && msg.Parts[j].Text != "" {
					partRes, partErr := p.engine.Process(msg.Parts[j].Text, session, action)
					if partErr != nil {
						return fmt.Errorf("pii plugin: failed to process message part: %w", partErr)
					}
					if partRes.Blocked {
						return normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "pii_violation", partRes.BlockReason, nil)
					}
					msg.Parts[j].Text = partRes.Text
				}
			}
		}

		msg.Content = res.Text
		for k := range msg.ToolCalls {
			if msg.ToolCalls[k].Function.Arguments != "" {
				argRes, argErr := p.engine.Process(msg.ToolCalls[k].Function.Arguments, session, action)
				if argErr != nil {
					return fmt.Errorf("pii plugin: failed to process tool call arguments: %w", argErr)
				}
				if argRes.Blocked {
					return normalize.NewGatewayError(http.StatusBadRequest, "invalid_request_error", "pii_violation", argRes.BlockReason, nil)
				}
				if len(argRes.Detections) > 0 {
					pCtx.Detections = append(pCtx.Detections, argRes.Detections...)
				}
				msg.ToolCalls[k].Function.Arguments = argRes.Text
			}
		}
		req.Messages[i] = msg
		sessions[i] = session
	}

	pCtx.PIISessions = sessions
	if action == pii.ActionAnonymize {
		pCtx.StreamRestorer = pii.NewStreamRestorer(p.engine, sessions)
		pCtx.ReasoningRestorer = pii.NewStreamRestorer(p.engine, sessions)
		pCtx.ToolArgRestorers = make(map[int]*pii.StreamRestorer)
	}
	return nil
}

func (p *PIIPlugin) OnResponse(ctx context.Context, pCtx *PluginContext, resp *provider.ChatResponse) error {
	if resp == nil || len(resp.Choices) == 0 || len(pCtx.PIISessions) == 0 {
		return nil
	}

	// Only restore placeholders if action is ActionAnonymize
	if pCtx.PIIAction != pii.ActionAnonymize {
		return nil
	}

	for i := range resp.Choices {
		choice := &resp.Choices[i]
		if choice.Message.Content != "" {
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				restored, err := p.engine.Deanonymize(choice.Message.Content, session)
				if err == nil {
					choice.Message.Content = restored
				}
			}
		}
		if choice.Message.ReasoningContent != "" {
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				restored, err := p.engine.Deanonymize(choice.Message.ReasoningContent, session)
				if err == nil {
					choice.Message.ReasoningContent = restored
				}
			}
		}
		for k := range choice.Message.ToolCalls {
			args := choice.Message.ToolCalls[k].Function.Arguments
			if args == "" {
				continue
			}
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				if restored, err := p.engine.Deanonymize(args, session); err == nil {
					args = restored
				}
			}
			choice.Message.ToolCalls[k].Function.Arguments = args
		}
	}
	return nil
}

func (p *PIIPlugin) OnStreamEvent(ctx context.Context, pCtx *PluginContext, event *provider.StreamEvent) error {
	if event == nil || len(pCtx.PIISessions) == 0 {
		return nil
	}

	if pCtx.PIIAction != pii.ActionAnonymize {
		return nil
	}

	modified := false
	if event.Content != "" {
		if pCtx.StreamRestorer != nil {
			restored, mod := pCtx.StreamRestorer.ProcessChunk(event.Content)
			if mod {
				event.Content = restored
				modified = true
			}
		} else {
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				restored, err := p.engine.Deanonymize(event.Content, session)
				if err == nil && restored != event.Content {
					event.Content = restored
					modified = true
				}
			}
		}
	}
	if event.ReasoningContent != "" {
		if pCtx.ReasoningRestorer != nil {
			restored, mod := pCtx.ReasoningRestorer.ProcessChunk(event.ReasoningContent)
			if mod {
				event.ReasoningContent = restored
				modified = true
			}
		} else {
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				restored, err := p.engine.Deanonymize(event.ReasoningContent, session)
				if err == nil && restored != event.ReasoningContent {
					event.ReasoningContent = restored
					modified = true
				}
			}
		}
	}
	for k := range event.ToolCalls {
		args := event.ToolCalls[k].Function.Arguments
		if args == "" {
			continue
		}
		if pCtx.ToolArgRestorers != nil {
			idx := event.ToolCalls[k].Index
			restorer, ok := pCtx.ToolArgRestorers[idx]
			if !ok {
				restorer = pii.NewStreamRestorer(p.engine, pCtx.PIISessions)
				pCtx.ToolArgRestorers[idx] = restorer
			}
			restored, mod := restorer.ProcessChunk(args)
			if mod {
				event.ToolCalls[k].Function.Arguments = restored
				modified = true
			}
		} else {
			for _, session := range pCtx.PIISessions {
				if session == nil {
					continue
				}
				if restored, err := p.engine.Deanonymize(args, session); err == nil && restored != args {
					args = restored
					modified = true
				}
			}
			event.ToolCalls[k].Function.Arguments = args
		}
	}

	// Clear stale RawChunk whenever content/reasoning/tool arguments were rewritten or buffered
	// so handlers re-serialize from the restored delta fields instead of leaking
	// un-restored placeholders like [EMAIL_1].
	if modified {
		event.RawChunk = nil
	}
	return nil
}
