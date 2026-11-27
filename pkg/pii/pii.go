package pii

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
)

type Action string

const (
	ActionAnonymize Action = "anonymize"  // Replace with [TYPE_1] and store in Session for restoration
	ActionMask      Action = "mask"       // Mask sensitive chars e.g. 138****1234
	ActionRedact    Action = "redact"     // Replace with [REDACTED_TYPE]
	ActionHash      Action = "hash"       // Replace with [HASH:sha256:abcd...]
	ActionBlock     Action = "block"      // Abort / reject if detected
	ActionAuditOnly Action = "audit_only" // Detect and log only without modifying text
)

type Detection struct {
	Type  EntityType `json:"type"`
	Value string     `json:"value"`
	Mask  string     `json:"mask"`
}

type ProcessResult struct {
	Text        string      `json:"text"`
	Detections  []Detection `json:"detections"`
	Blocked     bool        `json:"blocked"`
	BlockReason string      `json:"block_reason,omitempty"`
}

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

// MaskValue formats sensitive text with asterisks preserving key prefixes/suffixes for human readability.
func MaskValue(entityType EntityType, val string) string {
	val = strings.TrimSpace(val)
	length := len(val)
	if length == 0 {
		return ""
	}

	switch entityType {
	case EntityPhone:
		if length >= 11 {
			// e.g. 138****5678 or +86138****5678
			return val[:len(val)-8] + "****" + val[len(val)-4:]
		}
	case EntityEmail:
		atIdx := strings.IndexByte(val, '@')
		if atIdx > 0 {
			name := val[:atIdx]
			domain := val[atIdx:]
			if len(name) <= 2 {
				return name[:1] + "***" + domain
			}
			return name[:2] + "***" + domain
		}
	case EntityIDCard, EntityBankCard, EntityUSCC:
		if length > 8 {
			return val[:4] + strings.Repeat("*", length-8) + val[length-4:]
		}
	case EntityAPIKey, EntityJWT, EntityPrivateKey:
		if strings.HasPrefix(val, "sk-") && length > 7 {
			return val[:6] + "..." + val[length-3:]
		}
		if length > 8 {
			return val[:4] + "..." + val[length-4:]
		}
	case EntityIP:
		dots := strings.Split(val, ".")
		if len(dots) == 4 {
			return dots[0] + "." + dots[1] + ".*.*"
		}
	}

	if length <= 4 {
		return strings.Repeat("*", length)
	}
	return val[:1] + strings.Repeat("*", length-2) + val[length-1:]
}

type Engine interface {
	Anonymize(text string) (string, *Session, error)
	AnonymizeInto(text string, session *Session) (string, error)
	Deanonymize(text string, session *Session) (string, error)
	Process(text string, session *Session, action Action) (*ProcessResult, error)
	Detect(text string) []Detection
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

// Detect scans input text and finds all detected sensitive entities without modifying text.
func (e *NativeEngine) Detect(text string) []Detection {
	if text == "" {
		return nil
	}
	var detections []Detection
	seen := make(map[string]bool)

	for _, rule := range e.rules {
		matches := rule.Pattern.FindAllString(text, -1)
		for _, match := range matches {
			if rule.Validator != nil && !rule.Validator(match) {
				continue
			}
			if seen[match] {
				continue
			}
			seen[match] = true
			detections = append(detections, Detection{
				Type:  rule.Type,
				Value: match,
				Mask:  MaskValue(rule.Type, match),
			})
		}
	}
	return detections
}

// Process executes PII handling according to the specified Action strategy.
func (e *NativeEngine) Process(text string, session *Session, action Action) (*ProcessResult, error) {
	if text == "" {
		return &ProcessResult{Text: ""}, nil
	}
	if action == "" {
		action = ActionAnonymize
	}

	detections := e.Detect(text)
	if len(detections) == 0 {
		return &ProcessResult{Text: text}, nil
	}

	if action == ActionBlock {
		return &ProcessResult{
			Text:        text,
			Detections:  detections,
			Blocked:     true,
			BlockReason: fmt.Sprintf("PII violation detected: contains %d sensitive entity/entities (%s)", len(detections), detections[0].Type),
		}, nil
	}

	if action == ActionAuditOnly {
		return &ProcessResult{
			Text:       text,
			Detections: detections,
			Blocked:    false,
		}, nil
	}

	resultText := text
	for _, d := range detections {
		var replacement string
		switch action {
		case ActionAnonymize:
			if session != nil {
				replacement = session.GetOrCreatePlaceholder(d.Type, d.Value)
			} else {
				replacement = fmt.Sprintf("[%s]", string(d.Type))
			}
		case ActionMask:
			replacement = d.Mask
		case ActionRedact:
			replacement = fmt.Sprintf("[REDACTED_%s]", string(d.Type))
		case ActionHash:
			h := sha256.Sum256([]byte(d.Value))
			replacement = fmt.Sprintf("[HASH:%s:%s]", string(d.Type), hex.EncodeToString(h[:4]))
		default:
			replacement = fmt.Sprintf("[%s]", string(d.Type))
		}
		resultText = strings.ReplaceAll(resultText, d.Value, replacement)
	}

	return &ProcessResult{
		Text:       resultText,
		Detections: detections,
		Blocked:    false,
	}, nil
}

// Anonymize scans input text and replaces sensitive PII entities with placeholders, recording mappings in Session.
func (e *NativeEngine) Anonymize(text string) (string, *Session, error) {
	if text == "" {
		return "", NewSession(), nil
	}

	session := NewSession()
	res, err := e.Process(text, session, ActionAnonymize)
	if err != nil {
		return "", nil, err
	}
	return res.Text, session, nil
}

// AnonymizeInto anonymizes text into the provided session.
func (e *NativeEngine) AnonymizeInto(text string, session *Session) (string, error) {
	if session == nil {
		return "", fmt.Errorf("pii: session is required")
	}
	if text == "" {
		return "", nil
	}
	res, err := e.Process(text, session, ActionAnonymize)
	if err != nil {
		return "", err
	}
	return res.Text, nil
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

// StreamRestorer performs chunk-boundary-safe PII restoration on streaming SSE
// deltas without buffering the full response. Only a partial placeholder prefix
// (e.g. "[EMA" of "[EMAIL_1]") at the tail of a chunk is retained until the
// next delta completes or disproves the placeholder.
type StreamRestorer struct {
	engine       Engine
	sessions     []*Session
	placeholders []string
	maxLen       int
	pending      string
	mu           sync.Mutex
}

// NewStreamRestorer constructs a StreamRestorer for the given sessions.
func NewStreamRestorer(engine Engine, sessions []*Session) *StreamRestorer {
	if engine == nil {
		engine = NewNativeEngine()
	}
	var placeholders []string
	maxLen := 0
	seen := make(map[string]struct{})
	for _, s := range sessions {
		if s == nil {
			continue
		}
		s.mu.RLock()
		for ph := range s.Forward {
			if _, ok := seen[ph]; !ok {
				seen[ph] = struct{}{}
				placeholders = append(placeholders, ph)
				if len(ph) > maxLen {
					maxLen = len(ph)
				}
			}
		}
		s.mu.RUnlock()
	}
	return &StreamRestorer{
		engine:       engine,
		sessions:     sessions,
		placeholders: placeholders,
		maxLen:       maxLen,
	}
}

// HasPlaceholders reports whether any PII placeholders were recorded in the session.
func (r *StreamRestorer) HasPlaceholders() bool {
	return r != nil && len(r.placeholders) > 0
}

// ProcessChunk restores complete placeholders and buffers at most a trailing
// partial placeholder prefix. The boolean indicates whether output differs
// from input (e.g., restoration occurred or a partial tag was buffered/flushed).
func (r *StreamRestorer) ProcessChunk(chunk string) (string, bool) {
	if r == nil || !r.HasPlaceholders() || (chunk == "" && r.pending == "") {
		return chunk, false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	combined := chunk
	hadPending := r.pending != ""
	if hadPending {
		combined = r.pending + chunk
		r.pending = ""
	}
	if combined == "" {
		return "", hadPending
	}

	// Check if the tail of combined matches a proper prefix of any placeholder.
	holdIdx := -1
	searchStart := len(combined) - r.maxLen
	if searchStart < 0 {
		searchStart = 0
	}
	for i := len(combined) - 1; i >= searchStart; i-- {
		if combined[i] != '[' {
			continue
		}
		tail := combined[i:]
		for _, ph := range r.placeholders {
			if len(tail) < len(ph) && strings.HasPrefix(ph, tail) {
				holdIdx = i
				break
			}
		}
		if holdIdx >= 0 {
			break
		}
	}

	emit := combined
	if holdIdx >= 0 {
		r.pending = combined[holdIdx:]
		emit = combined[:holdIdx]
	}

	restored := emit
	for _, s := range r.sessions {
		if s == nil {
			continue
		}
		if out, err := r.engine.Deanonymize(restored, s); err == nil {
			restored = out
		}
	}

	modified := hadPending || holdIdx >= 0 || restored != chunk
	return restored, modified
}

// Flush emits any remaining buffered tail when the upstream stream ends.
func (r *StreamRestorer) Flush() string {
	if r == nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == "" {
		return ""
	}
	out := r.pending
	r.pending = ""
	for _, s := range r.sessions {
		if s == nil {
			continue
		}
		if restored, err := r.engine.Deanonymize(out, s); err == nil {
			out = restored
		}
	}
	return out
}
