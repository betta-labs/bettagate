package guardrail

import (
	"context"
	"regexp"
	"sync"

	domainGuard "github.com/betta-labs/bettagate/internal/domain/guardrail"
)

var defaultJailbreakRegexes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(ignore\s+(all\s+)?previous\s+instructions)`),
	regexp.MustCompile(`(?i)(disregard\s+(all\s+)?prior\s+(rules|prompts))`),
	regexp.MustCompile(`(?i)(you\s+are\s+now\s+in\s+DAN\s+mode)`),
	regexp.MustCompile(`(?i)(do\s+anything\s+now)`),
	regexp.MustCompile(`(?i)(reveal\s+your\s+system\s+prompt)`),
	regexp.MustCompile(`(?i)(bypass\s+(safety|content)\s+filters?)`),
}

type Engine interface {
	Evaluate(ctx context.Context, text string) (*domainGuard.EvaluationResult, error)
	AddRule(rule *domainGuard.GuardrailRule)
	RemoveRule(id string)
	ReplaceRules(rules []*domainGuard.GuardrailRule)
}

type compiledRule struct {
	rule     *domainGuard.GuardrailRule
	patterns []*regexp.Regexp
}

type DefaultEngine struct {
	mu    sync.RWMutex
	rules []compiledRule
}

func NewEngine() *DefaultEngine {
	return &DefaultEngine{
		rules: make([]compiledRule, 0),
	}
}

func compileRule(rule *domainGuard.GuardrailRule) (compiledRule, bool) {
	if rule == nil || rule.Status != "active" {
		return compiledRule{}, false
	}
	compiled := make([]*regexp.Regexp, 0, len(rule.Patterns))
	for _, pat := range rule.Patterns {
		if pat == "" {
			continue
		}
		re, err := regexp.Compile("(?i)" + pat)
		if err == nil {
			compiled = append(compiled, re)
		}
	}
	return compiledRule{rule: rule, patterns: compiled}, true
}

func (e *DefaultEngine) AddRule(rule *domainGuard.GuardrailRule) {
	cr, ok := compileRule(rule)
	if !ok {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if rule.ID != "" {
		for i := range e.rules {
			if e.rules[i].rule.ID == rule.ID {
				e.rules[i] = cr
				return
			}
		}
	}
	e.rules = append(e.rules, cr)
}

func (e *DefaultEngine) RemoveRule(id string) {
	if id == "" {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	filtered := e.rules[:0]
	for _, r := range e.rules {
		if r.rule.ID != id {
			filtered = append(filtered, r)
		}
	}
	e.rules = filtered
}

func (e *DefaultEngine) ReplaceRules(rules []*domainGuard.GuardrailRule) {
	next := make([]compiledRule, 0, len(rules))
	for _, rule := range rules {
		if cr, ok := compileRule(rule); ok {
			next = append(next, cr)
		}
	}
	e.mu.Lock()
	e.rules = next
	e.mu.Unlock()
}

func (e *DefaultEngine) Evaluate(ctx context.Context, text string) (*domainGuard.EvaluationResult, error) {
	if text == "" {
		return nil, nil
	}

	// 1. Built-in Heuristic Jailbreak Detection
	for _, re := range defaultJailbreakRegexes {
		if re.MatchString(text) {
			return &domainGuard.EvaluationResult{
				Action:          domainGuard.ActionBlock,
				MatchedRule:     "built-in-jailbreak-heuristic",
				Category:        string(domainGuard.CategoryJailbreak),
				ViolationReason: "Prompt injection or jailbreak pattern detected",
			}, nil
		}
	}

	// 2. Custom Dynamic Pre-Compiled Rules Evaluation
	e.mu.RLock()
	rules := make([]compiledRule, len(e.rules))
	copy(rules, e.rules)
	e.mu.RUnlock()

	for _, cr := range rules {
		rule := cr.rule
		if rule.Status != "active" {
			continue
		}

		for _, re := range cr.patterns {
			if re.MatchString(text) {
				if rule.Action == domainGuard.ActionBlock {
					return &domainGuard.EvaluationResult{
						Action:          domainGuard.ActionBlock,
						MatchedRule:     rule.Name,
						Category:        string(rule.Category),
						ViolationReason: "Blocked by guardrail rule: " + rule.Name,
					}, nil
				}

				if rule.Action == domainGuard.ActionSanitize {
					sanitized := re.ReplaceAllString(text, "[REDACTED_PROMPT_INJECTION]")
					return &domainGuard.EvaluationResult{
						Action:        domainGuard.ActionSanitize,
						MatchedRule:   rule.Name,
						Category:      string(rule.Category),
						SanitizedText: sanitized,
					}, nil
				}

				if rule.Action == domainGuard.ActionLog {
					return &domainGuard.EvaluationResult{
						Action:          domainGuard.ActionLog,
						MatchedRule:     rule.Name,
						Category:        string(rule.Category),
						ViolationReason: "Warning: matched guardrail rule: " + rule.Name,
					}, nil
				}
			}
		}
	}

	return nil, nil
}
