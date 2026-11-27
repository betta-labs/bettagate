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

func TestValidationAlgorithms(t *testing.T) {
	// 1. Luhn Bank Card Validation
	validCard := "4532015112830366" // Visa test number (valid Luhn)
	invalidCard := "4532015112830367"
	if !ValidateLuhn(validCard) {
		t.Errorf("expected %s to pass Luhn check", validCard)
	}
	if ValidateLuhn(invalidCard) {
		t.Errorf("expected %s to fail Luhn check", invalidCard)
	}

	// 2. Chinese 18-digit ID Card ISO 7064 MOD 11-2 Validation
	// 110101199003072375 has checksum 5
	validID := "110101199003072375"
	invalidID := "110101199003072370"
	if !ValidateIDCard18(validID) {
		t.Errorf("expected %s to pass ID card checksum", validID)
	}
	if ValidateIDCard18(invalidID) {
		t.Errorf("expected %s to fail ID card checksum", invalidID)
	}

	// 3. Chinese USCC (91350100M000100Y43)
	validUSCC := "91350100M000100Y43"
	if !ValidateUSCC(validUSCC) {
		t.Errorf("expected %s to pass USCC check", validUSCC)
	}
}

func TestPIIActions(t *testing.T) {
	engine := NewNativeEngine()
	text := "OpenAI secret sk-12345678901234567890abcdef and phone 13812345678"

	// 1. Mask Action
	maskRes, err := engine.Process(text, nil, ActionMask)
	if err != nil {
		t.Fatalf("mask failed: %v", err)
	}
	if !strings.Contains(maskRes.Text, "138****5678") {
		t.Errorf("expected masked phone 138****5678, got: %s", maskRes.Text)
	}
	if strings.Contains(maskRes.Text, "sk-12345678901234567890abcdef") {
		t.Errorf("raw api key leaked in masked text: %s", maskRes.Text)
	}

	// 2. Redact Action
	redactRes, err := engine.Process(text, nil, ActionRedact)
	if err != nil {
		t.Fatalf("redact failed: %v", err)
	}
	if !strings.Contains(redactRes.Text, "[REDACTED_APIKEY]") || !strings.Contains(redactRes.Text, "[REDACTED_PHONE]") {
		t.Errorf("expected redact placeholders, got: %s", redactRes.Text)
	}

	// 3. Hash Action
	hashRes, err := engine.Process(text, nil, ActionHash)
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if !strings.Contains(hashRes.Text, "[HASH:APIKEY:") || !strings.Contains(hashRes.Text, "[HASH:PHONE:") {
		t.Errorf("expected hash placeholders, got: %s", hashRes.Text)
	}

	// 4. Block Action
	blockRes, err := engine.Process(text, nil, ActionBlock)
	if err != nil {
		t.Fatalf("block process returned unexpected error: %v", err)
	}
	if !blockRes.Blocked {
		t.Errorf("expected blockRes.Blocked to be true")
	}

	// 5. AuditOnly Action
	auditRes, err := engine.Process(text, nil, ActionAuditOnly)
	if err != nil {
		t.Fatalf("audit process failed: %v", err)
	}
	if auditRes.Text != text {
		t.Errorf("expected AuditOnly to leave text unchanged, got: %s", auditRes.Text)
	}
	if len(auditRes.Detections) < 2 {
		t.Errorf("expected at least 2 detections in audit mode, got: %d", len(auditRes.Detections))
	}
}

func TestStreamRestorer_SplitPlaceholders(t *testing.T) {
	engine := NewNativeEngine()
	session := NewSession()
	_, err := engine.AnonymizeInto("Mail alice@example.com or call 13812345678", session)
	if err != nil {
		t.Fatalf("AnonymizeInto failed: %v", err)
	}

	restorer := NewStreamRestorer(engine, []*Session{session})
	if !restorer.HasPlaceholders() {
		t.Fatal("expected HasPlaceholders to be true")
	}

	chunks := []string{
		"Sent to [EMA",
		"IL_1] and [PH",
		"ONE_1] ok [note: hi",
		"] done [EM",
	}

	var out strings.Builder
	var anyModified bool
	for _, c := range chunks {
		part, mod := restorer.ProcessChunk(c)
		if mod {
			anyModified = true
		}
		out.WriteString(part)
	}
	out.WriteString(restorer.Flush())

	if !anyModified {
		t.Error("expected modified flag to be true")
	}
	want := "Sent to alice@example.com and 13812345678 ok [note: hi] done [EM"
	if out.String() != want {
		t.Errorf("stream restoration mismatch:\ngot:  %q\nwant: %q", out.String(), want)
	}
}
