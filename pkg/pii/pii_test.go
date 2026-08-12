package pii

import (
	"strings"
	"testing"
)

func TestPIIAnonymizeAndDeanonymize(t *testing.T) {
	engine := NewNativeEngine()

	prompt := "Please register user alice@example.com with phone 13812345678 and IP 192.168.1.100."
	anonymized, session, err := engine.Anonymize(prompt)
	if err != nil {
		t.Fatalf("failed to anonymize prompt: %v", err)
	}

	// Verify PII is masked
	if strings.Contains(anonymized, "alice@example.com") {
		t.Errorf("anonymized prompt leaked email address: %s", anonymized)
	}
	if strings.Contains(anonymized, "13812345678") {
		t.Errorf("anonymized prompt leaked phone number: %s", anonymized)
	}
	if strings.Contains(anonymized, "192.168.1.100") {
		t.Errorf("anonymized prompt leaked IP address: %s", anonymized)
	}

	// Verify placeholders
	if !strings.Contains(anonymized, "[EMAIL_1]") {
		t.Errorf("expected [EMAIL_1] placeholder, got: %s", anonymized)
	}
	if !strings.Contains(anonymized, "[PHONE_1]") {
		t.Errorf("expected [PHONE_1] placeholder, got: %s", anonymized)
	}
	if !strings.Contains(anonymized, "[IP_1]") {
		t.Errorf("expected [IP_1] placeholder, got: %s", anonymized)
	}

	// Simulate LLM response referencing placeholders
	llmResponse := "Successfully registered [EMAIL_1] with phone [PHONE_1] on IP [IP_1]."
	restored, err := engine.Deanonymize(llmResponse, session)
	if err != nil {
		t.Fatalf("failed to deanonymize response: %v", err)
	}

	expectedRestored := "Successfully registered alice@example.com with phone 13812345678 on IP 192.168.1.100."
	if restored != expectedRestored {
		t.Errorf("restored text mismatch.\nGot:  %s\nWant: %s", restored, expectedRestored)
	}
}

func TestDeduplicationSameSecret(t *testing.T) {
	engine := NewNativeEngine()
	prompt := "Contact user1@test.com or user1@test.com for details."

	anonymized, session, err := engine.Anonymize(prompt)
	if err != nil {
		t.Fatalf("failed to anonymize: %v", err)
	}

	// Should create only [EMAIL_1] and reuse it
	if strings.Contains(anonymized, "[EMAIL_2]") {
		t.Errorf("expected deduplicated placeholder [EMAIL_1], got multiple placeholders: %s", anonymized)
	}

	count := strings.Count(anonymized, "[EMAIL_1]")
	if count != 2 {
		t.Errorf("expected [EMAIL_1] to appear twice, got %d times", count)
	}

	_ = session
}

func TestNoPIIText(t *testing.T) {
	engine := NewNativeEngine()
	prompt := "Write a python function to calculate fibonacci numbers."

	anonymized, session, err := engine.Anonymize(prompt)
	if err != nil {
		t.Fatalf("failed to anonymize: %v", err)
	}

	if anonymized != prompt {
		t.Errorf("expected non-PII text to remain unchanged. Got: %s", anonymized)
	}

	restored, err := engine.Deanonymize(anonymized, session)
	if err != nil {
		t.Fatalf("failed to deanonymize: %v", err)
	}

	if restored != prompt {
		t.Errorf("expected restored text to equal prompt. Got: %s", restored)
	}
}

func TestAnonymizeInto_SharedSession(t *testing.T) {
	engine := NewNativeEngine()
	session := NewSession()

	content, err := engine.AnonymizeInto("Contact alice@example.com", session)
	if err != nil {
		t.Fatalf("AnonymizeInto failed: %v", err)
	}
	if !strings.Contains(content, "[EMAIL_1]") {
		t.Fatalf("expected [EMAIL_1] in content, got %q", content)
	}

	// A second part containing the same secret must reuse the same placeholder
	// instead of creating [EMAIL_2].
	part, err := engine.AnonymizeInto("also reach alice@example.com", session)
	if err != nil {
		t.Fatalf("AnonymizeInto (part) failed: %v", err)
	}
	if strings.Contains(part, "[EMAIL_2]") {
		t.Errorf("expected placeholder reuse, got %q", part)
	}
	if !strings.Contains(part, "[EMAIL_1]") {
		t.Errorf("expected [EMAIL_1] in part, got %q", part)
	}

	restored, err := engine.Deanonymize("Sent mail to [EMAIL_1]", session)
	if err != nil {
		t.Fatalf("Deanonymize failed: %v", err)
	}
	if restored != "Sent mail to alice@example.com" {
		t.Errorf("restore mismatch: %q", restored)
	}
}
