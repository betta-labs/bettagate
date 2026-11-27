package plugin

import (
	"context"
	"sync"

	"github.com/betta-labs/bettagate/internal/provider"
	"github.com/betta-labs/bettagate/pkg/pii"
)

// PluginContext carries metadata and mutable state throughout a request's lifecycle.
type PluginContext struct {
	mu                sync.RWMutex
	RequestID         string
	OrganizationID    string
	ApplicationID     string
	ProjectID         string
	APIKeyID          string
	UserID            string
	Model             string
	Headers           map[string]string
	Metadata          map[string]any
	PIISessions       []*pii.Session
	PIIAction         pii.Action
	Detections        []pii.Detection
	StreamRestorer    *pii.StreamRestorer
	ReasoningRestorer *pii.StreamRestorer
	ToolArgRestorers  map[int]*pii.StreamRestorer
	State             map[string]any
}

func NewPluginContext(requestID, orgID, appID, projectID, apiKeyID, model string) *PluginContext {
	return &PluginContext{
		RequestID:      requestID,
		OrganizationID: orgID,
		ApplicationID:  appID,
		ProjectID:      projectID,
		APIKeyID:       apiKeyID,
		Model:          model,
		Headers:        make(map[string]string),
		Metadata:       make(map[string]any),
		PIISessions:    make([]*pii.Session, 0),
		PIIAction:      pii.ActionAnonymize,
		Detections:     make([]pii.Detection, 0),
		State:          make(map[string]any),
	}
}

func (c *PluginContext) SetState(key string, val any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.State[key] = val
}

func (c *PluginContext) GetState(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.State[key]
	return val, ok
}

// Plugin defines lifecycle hooks for pluggable middleware components.
type Plugin interface {
	Name() string
	OnRequest(ctx context.Context, pCtx *PluginContext, req *provider.ChatRequest) error
	OnResponse(ctx context.Context, pCtx *PluginContext, resp *provider.ChatResponse) error
	OnStreamEvent(ctx context.Context, pCtx *PluginContext, event *provider.StreamEvent) error
	OnStreamComplete(ctx context.Context, pCtx *PluginContext) error
}

// BasePlugin provides default no-op implementations for the Plugin interface.
type BasePlugin struct{}

func (b *BasePlugin) OnRequest(ctx context.Context, pCtx *PluginContext, req *provider.ChatRequest) error {
	return nil
}
func (b *BasePlugin) OnResponse(ctx context.Context, pCtx *PluginContext, resp *provider.ChatResponse) error {
	return nil
}
func (b *BasePlugin) OnStreamEvent(ctx context.Context, pCtx *PluginContext, event *provider.StreamEvent) error {
	return nil
}
func (b *BasePlugin) OnStreamComplete(ctx context.Context, pCtx *PluginContext) error {
	return nil
}

// Runner orchestrates execution of multiple plugins in pipeline sequence.
type Runner struct {
	mu      sync.RWMutex
	plugins []Plugin
}

func NewRunner(plugins ...Plugin) *Runner {
	return &Runner{
		plugins: plugins,
	}
}

func (r *Runner) AddPlugin(p Plugin) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p != nil {
		r.plugins = append(r.plugins, p)
	}
}

func (r *Runner) Plugins() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()
	copied := make([]Plugin, len(r.plugins))
	copy(copied, r.plugins)
	return copied
}

func (r *Runner) ExecuteOnRequest(ctx context.Context, pCtx *PluginContext, req *provider.ChatRequest) error {
	if r == nil || len(r.plugins) == 0 || req == nil {
		return nil
	}
	plugins := r.Plugins()
	for _, p := range plugins {
		if err := p.OnRequest(ctx, pCtx, req); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) ExecuteOnResponse(ctx context.Context, pCtx *PluginContext, resp *provider.ChatResponse) error {
	if r == nil || len(r.plugins) == 0 || resp == nil {
		return nil
	}
	plugins := r.Plugins()
	// Execute in reverse order for response pipeline
	for i := len(plugins) - 1; i >= 0; i-- {
		p := plugins[i]
		if err := p.OnResponse(ctx, pCtx, resp); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) ExecuteOnStreamEvent(ctx context.Context, pCtx *PluginContext, event *provider.StreamEvent) error {
	if r == nil || len(r.plugins) == 0 || event == nil {
		return nil
	}
	plugins := r.Plugins()
	for i := len(plugins) - 1; i >= 0; i-- {
		p := plugins[i]
		if err := p.OnStreamEvent(ctx, pCtx, event); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) ExecuteOnStreamComplete(ctx context.Context, pCtx *PluginContext) error {
	if r == nil || len(r.plugins) == 0 {
		return nil
	}
	plugins := r.Plugins()
	for i := len(plugins) - 1; i >= 0; i-- {
		p := plugins[i]
		if err := p.OnStreamComplete(ctx, pCtx); err != nil {
			return err
		}
	}
	return nil
}
