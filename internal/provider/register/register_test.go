package register

import (
	"testing"

	"github.com/betta-labs/bettagate/internal/provider"
)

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
		p, err := factory.CreateProvider("prov-1", "test", typ, "", "key")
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
