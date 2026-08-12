package bedrock

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestSigV4_GetVanilla verifies against the official AWS Signature Version 4
// test suite vector ("get-vanilla"): https://docs.aws.amazon.com/general/latest/gr/sigv4-test-suite.html
func TestSigV4_GetVanilla(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "https://example.amazonaws.com/", nil)
	req.Header.Set("x-amz-date", "20150830T123600Z")
	now := time.Date(2015, 8, 30, 12, 36, 0, 0, time.UTC)

	// Official vector signs only host;x-amz-date (no content-sha256 header).
	if err := signV4(req, nil, "us-east-1", "service", "AKIDEXAMPLE", "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY", []string{"host", "x-amz-date"}, now); err != nil {
		t.Fatalf("signRequest failed: %v", err)
	}

	const wantSignature = "5fa00fa31553b73ebf1942676e86291e8372ff2a2260956d9b8aae1d763fbf31"
	auth := req.Header.Get("Authorization")
	if !strings.Contains(auth, "Signature="+wantSignature) {
		t.Errorf("unexpected signature.\nGot:  %s\nWant: %s", auth, wantSignature)
	}
	if !strings.Contains(auth, "Credential=AKIDEXAMPLE/20150830/us-east-1/service/aws4_request") {
		t.Errorf("unexpected credential scope: %s", auth)
	}
}

func TestSigV4_SessionTokenIncluded(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "https://bedrock-runtime.us-east-1.amazonaws.com/model/m/converse", strings.NewReader(`{}`))
	now := time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)

	if err := signRequest(req, []byte(`{}`), "us-east-1", "AK", "SK", "session-123", now); err != nil {
		t.Fatalf("signRequest failed: %v", err)
	}
	if req.Header.Get("x-amz-security-token") != "session-123" {
		t.Errorf("missing x-amz-security-token: %q", req.Header.Get("x-amz-security-token"))
	}
	if !strings.Contains(req.Header.Get("Authorization"), "SignedHeaders=host;x-amz-content-sha256;x-amz-date;x-amz-security-token") {
		t.Errorf("session token not signed: %s", req.Header.Get("Authorization"))
	}
}
