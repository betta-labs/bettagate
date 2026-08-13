package openai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestRawResponses_ModelInjection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var payload struct {
			Model string `json:"model"`
			Input string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.Model != "gpt-5-upstream" || payload.Input != "hello" {
			t.Errorf("payload mismatch: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"resp_1","object":"response"}`))
	}))
	defer srv.Close()

	client := NewClient("prov-1", "OpenAI", srv.URL, "key", nil)
	resp, err := client.RawResponses(context.Background(), &provider.RawRequest{
		Model: "gpt-alias", UpstreamModel: "gpt-5-upstream",
		Body: []byte(`{"model":"gpt-alias","input":"hello"}`),
	})
	if err != nil {
		t.Fatalf("RawResponses failed: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !json.Valid(body) {
		t.Errorf("expected valid JSON response, got %q", body)
	}
}
