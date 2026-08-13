package routing_test

import (
	"encoding/json"
	"testing"

	"github.com/betta-labs/bettagate/internal/routing"
)

func TestRoutingRuleNotifyPayloadUnmarshal(t *testing.T) {
	raw := `{"rule_id":"123e4567-e89b-12d3-a456-426614174000","org_id":"00000000-0000-0000-0000-000000000001","match_model":"gpt-4o"}`

	var payload routing.RoutingRuleNotifyPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("failed to unmarshal notify payload: %v", err)
	}

	if payload.RuleID != "123e4567-e89b-12d3-a456-426614174000" {
		t.Errorf("got rule_id %q, want %q", payload.RuleID, "123e4567-e89b-12d3-a456-426614174000")
	}
	if payload.OrgID != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("got org_id %q", payload.OrgID)
	}
	if payload.MatchModel != "gpt-4o" {
		t.Errorf("got match_model %q", payload.MatchModel)
	}
}
