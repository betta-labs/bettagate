package register

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

func testServiceAccountJSON(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	sa := map[string]any{
		"project_id":   "test-project",
		"client_email": "sa@test-project.iam.gserviceaccount.com",
		"private_key":  string(pemBytes),
		"token_uri":    "https://oauth2.googleapis.com/token",
	}
	raw, _ := json.Marshal(sa)
	return string(raw)
}

func TestNewProviderTypesRegistered(t *testing.T) {
	factory := provider.NewDefaultFactory(nil)
	types := []provider.ProviderType{
		provider.ProviderTypeMistral,
		provider.ProviderTypeCohere,
		provider.ProviderTypeOllama,
		provider.ProviderTypeYi,
		provider.ProviderTypeBaichuan,
		provider.ProviderTypeHunyuan,
		provider.ProviderTypeVertexAI,
	}
	for _, typ := range types {
		apiKey := "key"
		if typ == provider.ProviderTypeVertexAI {
			apiKey = testServiceAccountJSON(t)
		}
		p, err := factory.CreateProvider(typ, provider.Config{
			ID: "prov-1", Name: "test", BaseURL: "", APIKey: apiKey,
		})
		if err != nil {
			t.Fatalf("provider %q not registered: %v", typ, err)
		}
		if p.Type() != typ {
			t.Errorf("provider %q reported type %q", typ, p.Type())
		}
		if p.ID() != "prov-1" {
			t.Errorf("provider %q id mismatch", typ)
		}
	}
}

func TestConstructorValidation(t *testing.T) {
	factory := provider.NewDefaultFactory(nil)
	tests := []struct {
		name string
		typ  provider.ProviderType
		cfg  provider.Config
	}{
		{"openai missing api key", provider.ProviderTypeOpenAI, provider.Config{BaseURL: "https://api.openai.com/v1"}},
		{"deepseek missing api key", provider.ProviderTypeDeepSeek, provider.Config{BaseURL: "https://api.deepseek.com/v1"}},
		{"bedrock bare access key", provider.ProviderTypeBedrock, provider.Config{BaseURL: "us-east-1", APIKey: "AKIA123"}},
		{"vertexai invalid service account", provider.ProviderTypeVertexAI, provider.Config{BaseURL: "us-central1", APIKey: "not-json"}},
		{"azure missing base url", provider.ProviderTypeAzure, provider.Config{APIKey: "key"}},
		{"azure missing api key", provider.ProviderTypeAzure, provider.Config{BaseURL: "https://x.openai.azure.com/"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := factory.CreateProvider(tt.typ, tt.cfg); err == nil {
				t.Errorf("expected constructor error for %s", tt.name)
			}
		})
	}
}
