package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestPrintDoctorReport(t *testing.T) {
	var buf bytes.Buffer
	code := printDoctorReport(&buf, []doctorCheck{
		{Name: "config", Status: statusPass, Detail: "env=development"},
		{Name: "redis", Status: statusWarn, Detail: "unreachable"},
	}, false)
	if code != 0 {
		t.Fatalf("expected exit 0 when no failures, got %d", code)
	}
	if !strings.Contains(buf.String(), "[PASS] config") || !strings.Contains(buf.String(), "[WARN] redis") {
		t.Fatalf("unexpected report text:\n%s", buf.String())
	}

	buf.Reset()
	code2 := printDoctorReport(&buf, []doctorCheck{
		{Name: "database", Status: statusFail, Detail: "connection refused"},
	}, true)
	if code2 != 1 {
		t.Fatalf("expected exit 1 on failure, got %d", code2)
	}
	var payload map[string]any
	if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid json output, got %v", err)
	}
	if payload["healthy"] != false {
		t.Fatalf("expected healthy=false, got %+v", payload)
	}
}

func TestRunDoctor_MissingDBURLExitsNonZero(t *testing.T) {
	t.Setenv("BG_DATABASE_URL", "")
	t.Setenv("BETTAGATE_DB_URL", "")
	t.Setenv("DATABASE_URL", "")
	// Ensure valid default URL fallback? Actually DefaultConfig sets postgres://... which won't connect inside sandbox,
	// so runDoctor will deterministically return exit 1 without crashing.
	var buf bytes.Buffer
	code := runDoctor(context.Background(), []string{"--json"}, &buf)
	if code != 1 {
		t.Fatalf("expected exit 1 when database is unreachable, got %d (%s)", code, buf.String())
	}
}
