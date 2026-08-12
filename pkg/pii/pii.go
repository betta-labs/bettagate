package pii

import (
	"fmt"
	"strings"
	"sync"
)

// Session stores bidirectional mappings between anonymized placeholders and original secret values.
type Session struct {
	mu         sync.RWMutex
	Forward    map[string]string // [PLACEHOLDER] -> originalSecret
	Reverse    map[string]string // originalSecret -> [PLACEHOLDER]
	typeCounts map[EntityType]int
}

func NewSession() *Session {
	return &Session{
		Forward:    make(map[string]string),
		Reverse:    make(map[string]string),
		typeCounts: make(map[EntityType]int),
	}
}

// GetOrCreatePlaceholder assigns or retrieves a placeholder for a secret value.
func (s *Session) GetOrCreatePlaceholder(entityType EntityType, secret string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if placeholder, ok := s.Reverse[secret]; ok {
		return placeholder
	}

	s.typeCounts[entityType]++
	index := s.typeCounts[entityType]
	placeholder := fmt.Sprintf("[%s_%d]", string(entityType), index)

	s.Forward[placeholder] = secret
	s.Reverse[secret] = placeholder

	return placeholder
}

// Restore resolves a placeholder back to its original secret value.
func (s *Session) Restore(placeholder string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.Forward[placeholder]
	return val, ok
}

type Engine interface {
	Anonymize(text string) (string, *Session, error)
	Deanonymize(text string, session *Session) (string, error)
}

type NativeEngine struct {
	rules []Rule
}

func NewNativeEngine(rules ...Rule) *NativeEngine {
	if len(rules) == 0 {
		rules = DefaultRules
	}
	return &NativeEngine{rules: rules}
}

// Anonymize scans input text and replaces sensitive PII entities with placeholders, recording mappings in Session.
func (e *NativeEngine) Anonymize(text string) (string, *Session, error) {
	if text == "" {
		return "", NewSession(), nil
	}

	session := NewSession()
	anonymized := text

	for _, rule := range e.rules {
		matches := rule.Pattern.FindAllString(anonymized, -1)
		for _, match := range matches {
			placeholder := session.GetOrCreatePlaceholder(rule.Type, match)
			anonymized = strings.ReplaceAll(anonymized, match, placeholder)
		}
	}

	return anonymized, session, nil
}

// Deanonymize restores anonymized placeholders in response text back to original secret values using Session.
func (e *NativeEngine) Deanonymize(text string, session *Session) (string, error) {
	if text == "" || session == nil {
		return text, nil
	}

	session.mu.RLock()
	defer session.mu.RUnlock()

	restored := text
	for placeholder, original := range session.Forward {
		restored = strings.ReplaceAll(restored, placeholder, original)
	}

	return restored, nil
}
