package prompt

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	out, err := Render("You are {{role}} helping {{user}}.", map[string]string{"role": "a lawyer", "user": "Alice"})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if out != "You are a lawyer helping Alice." {
		t.Errorf("unexpected render: %q", out)
	}

	// No placeholders -> unchanged.
	plain, err := Render("hello world", nil)
	if err != nil || plain != "hello world" {
		t.Errorf("plain render mismatch: %q %v", plain, err)
	}

	// Missing variable -> explicit error.
	if _, err := Render("Hi {{name}}", map[string]string{}); err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("expected missing variable error, got %v", err)
	}

	// Unclosed placeholder -> error.
	if _, err := Render("Hi {{name", nil); err == nil {
		t.Error("expected unclosed placeholder error")
	}
}
