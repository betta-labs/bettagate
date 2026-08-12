package handler

import (
	"net/http/httptest"
	"testing"
)

func TestExtractRouteMetadata(t *testing.T) {
	req := httptest.NewRequest("POST", "/v1/chat/completions", nil)
	req.Header.Set("X-BettaGate-Tier", "gold")
	req.Header.Set("X-BettaGate-Canary", "true")
	req.Header.Set("X-Other", "ignored")

	meta := extractRouteMetadata(req)
	if meta["tier"] != "gold" {
		t.Errorf("expected tier=gold, got %q", meta["tier"])
	}
	if meta["canary"] != "true" {
		t.Errorf("expected canary=true, got %q", meta["canary"])
	}
	if _, ok := meta["other"]; ok {
		t.Error("non BettaGate header must not become routing metadata")
	}
}
