package provider_test

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestKeyRotator_SingleKey(t *testing.T) {
	kr := provider.NewKeyRotator("sk-single-key-123")
	if kr.Count() != 1 {
		t.Fatalf("expected 1 key, got %d", kr.Count())
	}
	if key := kr.GetKey(); key != "sk-single-key-123" {
		t.Errorf("expected sk-single-key-123, got %s", key)
	}
}

func TestKeyRotator_MultipleKeys(t *testing.T) {
	raw := "sk-key-1, sk-key-2;\nsk-key-3"
	kr := provider.NewKeyRotator(raw)
	if kr.Count() != 3 {
		t.Fatalf("expected 3 keys, got %d", kr.Count())
	}

	expected := []string{"sk-key-1", "sk-key-2", "sk-key-3", "sk-key-1"}
	for i, want := range expected {
		got := kr.GetKey()
		if got != want {
			t.Errorf("step %d: expected %s, got %s", i, want, got)
		}
	}
}

func TestKeyRotator_Empty(t *testing.T) {
	kr := provider.NewKeyRotator("")
	if kr.Count() != 0 {
		t.Errorf("expected 0 keys, got %d", kr.Count())
	}
	if key := kr.GetKey(); key != "" {
		t.Errorf("expected empty string, got %s", key)
	}
}
