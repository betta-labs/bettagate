package prompt

import (
	"errors"
	"fmt"
	"time"
)

// Prompt is a named, versioned prompt template owned by an organization.
type Prompt struct {
	ID             string         `json:"id"`
	OrgID          string         `json:"organization_id"`
	Name           string         `json:"name"`
	Description    *string        `json:"description,omitempty"`
	Status         string         `json:"status"` // active, disabled
	CurrentVersion *int           `json:"current_version,omitempty"`
	Template       string         `json:"template,omitempty"`
	Variables      []string       `json:"variables,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// PromptVersion is an immutable snapshot of a prompt template.
type PromptVersion struct {
	ID        string    `json:"id"`
	PromptID  string    `json:"prompt_id"`
	Version   int       `json:"version"`
	Template  string    `json:"template"`
	Variables []string  `json:"variables"`
	CreatedBy string    `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Render substitutes {{key}} placeholders with variable values. Missing
// variables are an explicit error (Explicit Configuration principle).
func Render(template string, vars map[string]string) (string, error) {
	// Fast path: no placeholders.
	hasPlaceholder := false
	for i := 0; i+4 <= len(template); i++ {
		if template[i] == '{' && template[i+1] == '{' {
			hasPlaceholder = true
			break
		}
	}
	if !hasPlaceholder {
		return template, nil
	}

	var out []byte
	i := 0
	for i < len(template) {
		if i+4 <= len(template) && template[i] == '{' && template[i+1] == '{' {
			end := -1
			for j := i + 2; j+1 < len(template); j++ {
				if template[j] == '}' && template[j+1] == '}' {
					end = j
					break
				}
			}
			if end < 0 {
				return "", errUnclosedPlaceholder
			}
			key := template[i+2 : end]
			value, ok := vars[key]
			if !ok {
				return "", errMissingVariable(key)
			}
			out = append(out, value...)
			i = end + 2
			continue
		}
		out = append(out, template[i])
		i++
	}
	return string(out), nil
}

var errUnclosedPlaceholder = errors.New("prompt: unclosed placeholder")

func errMissingVariable(key string) error {
	return fmt.Errorf("prompt: missing variable %q", key)
}
