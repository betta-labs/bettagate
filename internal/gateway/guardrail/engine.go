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
}

type DefaultEngine struct {
	mu    sync.RWMutex
	rules []*domainGuard.GuardrailRule
}

func NewEngine() *DefaultEngine {
	return &DefaultEngine{
		rules: make([]*domainGuard.GuardrailRule, 0),
	}
}

func (e *DefaultEngine) AddRule(rule *domainGuard.GuardrailRule) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if rule != nil && rule.Status == "active" {
		e.rules = append(e.rules, rule)
	}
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

	// 2. Custom Dynamic Rules Evaluation
	e.mu.RLock()
	rules := make([]*domainGuard.GuardrailRule, len(e.rules))
	copy(rules, e.rules)
	e.mu.RUnlock()

	for _, rule := range rules {
		if rule.Status != "active" {
			continue
		}

		for _, pat := range rule.Patterns {
			re, err := regexp.Compile("(?i)" + pat)
			if err != nil {
				continue
			}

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
