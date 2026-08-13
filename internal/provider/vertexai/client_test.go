package vertexai

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func serviceAccountJSON(t *testing.T, key *rsa.PrivateKey, tokenURL string) string {
	t.Helper()
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	sa := map[string]any{
		"project_id":   "my-project",
		"client_email": "sa@my-project.iam.gserviceaccount.com",
		"private_key":  string(pemBytes),
		"token_uri":    tokenURL,
	}
	raw, _ := json.Marshal(sa)
	return string(raw)
}

func TestChat_ServiceAccountAuthAndGenerateContent(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	var tokenCalls int32
	var genCalls int32

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			atomic.AddInt32(&tokenCalls, 1)
			if r.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
				t.Errorf("unexpected grant_type: %q", r.FormValue("grant_type"))
			}
			assertion := r.FormValue("assertion")
			if len(strings.Split(assertion, ".")) != 3 {
				t.Errorf("assertion not a JWT: %q", assertion)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-1", "expires_in": 3600})
		default:
			call := atomic.AddInt32(&genCalls, 1)
			if r.Header.Get("Authorization") != "Bearer tok-1" {
				t.Errorf("missing bearer token: %q", r.Header.Get("Authorization"))
			}
			if !strings.Contains(r.URL.Path, "/projects/my-project/locations/us-central1/publishers/google/models/gemini-2.0-flash:generateContent") {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			var payload struct {
				Contents []struct {
					Role  string `json:"role"`
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"contents"`
			}
			_ = json.NewDecoder(r.Body).Decode(&payload)
			want := "hello"
			if call > 1 {
				want = "x"
			}
			if len(payload.Contents) != 1 || payload.Contents[0].Parts[0].Text != want {
				t.Errorf("payload mismatch: %+v", payload)
			}
			_, _ = w.Write([]byte(`{
				"candidates":[{"content":{"role":"model","parts":[{"text":"vertex reply"}]},"finishReason":"STOP"}],
				"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":2,"totalTokenCount":5}
			}`))
		}
	}))
	defer srv.Close()

	client := NewClient("prov-v", "VertexAI", srv.URL, serviceAccountJSON(t, key, srv.URL+"/token"))
	resp, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:         "gemini-alias",
		UpstreamModel: "gemini-2.0-flash",
		Messages:      []provider.ChatMessage{{Role: "user", Content: "hello"}},
	})
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	if resp.Choices[0].Message.Content != "vertex reply" || resp.Usage.TotalTokens != 5 {
		t.Errorf("unexpected response: %+v", resp)
	}
	// Second call reuses the cached token.
	if _, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model: "m", UpstreamModel: "gemini-2.0-flash",
		Messages: []provider.ChatMessage{{Role: "user", Content: "x"}},
	}); err != nil {
		t.Fatalf("second Chat failed: %v", err)
	}
	if tokenCalls != 1 {
		t.Errorf("expected token minted once, got %d", tokenCalls)
	}
}

func TestChatStream_TextDeltasAndUsage(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-s", "expires_in": 3600})
			return
		}
		if !strings.Contains(r.URL.Path, ":streamGenerateContent") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, `data: {"candidates":[{"content":{"parts":[{"text":"Hel"}]}}]}`+"\n\n")
		_, _ = fmt.Fprintf(w, `data: {"candidates":[{"content":{"parts":[{"text":"lo"}]}}],"usageMetadata":{"promptTokenCount":2,"candidatesTokenCount":1,"totalTokenCount":3}}`+"\n\n")
	}))
	defer srv.Close()

	client := NewClient("prov-v", "VertexAI", srv.URL, serviceAccountJSON(t, key, srv.URL+"/token"))
	ch, err := client.ChatStream(context.Background(), &provider.ChatRequest{
		Model:    "gemini-2.0-flash",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}
	content := ""
	var usage *provider.Usage
	for ev := range ch {
		content += ev.Content
		if ev.Usage != nil {
			usage = ev.Usage
		}
	}
	if content != "Hello" || usage == nil || usage.TotalTokens != 3 {
		t.Errorf("stream mismatch: content=%q usage=%+v", content, usage)
	}
}

func TestNewClientWithConfig_MetadataRegion(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-r", "expires_in": 3600})
			return
		}
		if !strings.Contains(r.URL.Path, "/locations/asia-east1/publishers/google/models/gemini-2.0-flash:generateContent") {
			t.Errorf("metadata region not applied: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],
			"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":1,"totalTokenCount":2}
		}`))
	}))
	defer srv.Close()

	client, err := NewClientWithConfig(provider.Config{
		ID: "prov-v", Name: "VertexAI", BaseURL: srv.URL,
		APIKey:   serviceAccountJSON(t, key, srv.URL+"/token"),
		Metadata: map[string]any{provider.MetadataRegion: "asia-east1"},
	}, nil)
	if err != nil {
		t.Fatalf("NewClientWithConfig failed: %v", err)
	}
	if _, err := client.Chat(context.Background(), &provider.ChatRequest{
		Model:    "gemini-2.0-flash",
		Messages: []provider.ChatMessage{{Role: "user", Content: "hi"}},
	}); err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
}
