package routing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeHealthStore struct {
	down map[string]bool
}

func (f *fakeHealthStore) SetProviderHealth(providerID string, healthy bool, _ time.Duration) {
	if healthy {
		delete(f.down, providerID)
		return
	}
	f.down[providerID] = true
}

func (f *fakeHealthStore) IsProviderHealthDown(providerID string) bool {
	return f.down[providerID]
}

func TestHealthProber_RecordsSharedHealth(t *testing.T) {
	downSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer downSrv.Close()
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okSrv.Close()

	store := &fakeHealthStore{down: map[string]bool{}}
	hp := NewHealthProber(DefaultProbeInterval, time.Second, nil, nil)
	hp.SetHealthStore(store)

	hp.ProbeSingle(context.Background(), "prov-1", downSrv.URL)
	if !store.IsProviderHealthDown("prov-1") {
		t.Error("expected provider marked down after failed probe")
	}

	hp.ProbeSingle(context.Background(), "prov-1", okSrv.URL)
	if store.IsProviderHealthDown("prov-1") {
		t.Error("expected provider healthy after successful probe")
	}
}
