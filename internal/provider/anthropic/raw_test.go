package anthropic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func TestRawMessages_ModelInjectionAndPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages/count_tokens" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "sk-ant-test" {
			t.Errorf("missing x-api-key: %q", r.Header.Get("x-api-key"))
		}
		var payload struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if payload.Model != "claude-sonnet-upstream" {
			t.Errorf("model not injected: %q", payload.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"input_tokens":10,"output_tokens":5}`))
	}))
	defer srv.Close()

	client := NewClient("prov-a", "Anthropic", srv.URL, "sk-ant-test", nil)
	resp, err := client.RawMessages(context.Background(), &provider.RawRequest{
		Model: "claude-alias", UpstreamModel: "claude-sonnet-upstream",
		Body: []byte(`{"model":"claude-alias","max_tokens":100,"messages":[]}`),
	}, "/v1/messages/count_tokens")
	if err != nil {
		t.Fatalf("RawMessages failed: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.ContentType != "application/json" || resp.StatusCode != http.StatusOK {
		t.Errorf("unexpected response metadata: %+v", resp)
	}
	if len(body) == 0 {
		t.Error("expected non-empty response body")
	}
}

func TestRawMessages_ErrorMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"message":"bad request"}}`))
	}))
	defer srv.Close()

	client := NewClient("prov-a", "Anthropic", srv.URL, "sk-ant-test", nil)
	_, err := client.RawMessages(context.Background(), &provider.RawRequest{
		Model: "m", Body: []byte(`{"model":"m","max_tokens":10}`),
	}, "/v1/messages")
	if err == nil {
		t.Fatal("expected error for 400 response")
	}
}
