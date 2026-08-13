package provider

import (
	"strings"
	"sync/atomic"
)

// KeyRotator manages a pool of API keys for a single provider client instance,
// performing thread-safe atomic round-robin selection across multiple raw keys.
type KeyRotator struct {
	keys    []string
	counter uint64
}

// NewKeyRotator parses a raw credential string (which can contain a single key
// or multiple keys separated by commas, newlines, or semicolons).
func NewKeyRotator(rawKeys string) *KeyRotator {
	var keys []string
	for _, k := range strings.FieldsFunc(rawKeys, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	}) {
		k = strings.TrimSpace(k)
		if k != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 && strings.TrimSpace(rawKeys) != "" {
		keys = []string{strings.TrimSpace(rawKeys)}
	}
	return &KeyRotator{keys: keys}
}

// GetKey returns the next API key in round-robin sequence.
func (kr *KeyRotator) GetKey() string {
	if kr == nil || len(kr.keys) == 0 {
		return ""
	}
	if len(kr.keys) == 1 {
		return kr.keys[0]
	}
	idx := atomic.AddUint64(&kr.counter, 1) - 1
	return kr.keys[idx%uint64(len(kr.keys))]
}

// Count returns the number of API keys loaded in the pool.
func (kr *KeyRotator) Count() int {
	if kr == nil {
		return 0
	}
	return len(kr.keys)
}
