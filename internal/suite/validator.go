package suite

import (
	"fmt"
	"strings"
)

// knownScorers is the set of recognized scorer names.
var knownScorers = map[string]bool{
	"exact":       true,
	"contains":    true,
	"regex":       true,
	"levenshtein": true,
	"json_schema": true,
	"similarity":  true,
}

// ValidationError holds all validation failures for a suite.
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("suite validation failed: %s", strings.Join(e.Errors, "; "))
}

// Validate checks a suite for structural correctness.
func Validate(s *Suite) error {
	var errs []string

	if strings.TrimSpace(s.Name) == "" {
		errs = append(errs, "suite name is required")
	}
	if len(s.Cases) == 0 {
		errs = append(errs, "suite must have at least one case")
	}
	if s.Scorer != "" && !knownScorers[s.Scorer] {
		errs = append(errs, fmt.Sprintf("unknown suite-level scorer: %q", s.Scorer))
	}
	for i, c := range s.Cases {
		if strings.TrimSpace(c.Prompt) == "" {
			errs = append(errs, fmt.Sprintf("case %d: prompt is required", i))
		}
		if c.Scorer != "" && !knownScorers[c.Scorer] {
			errs = append(errs, fmt.Sprintf("case %d: unknown scorer: %q", i, c.Scorer))
		}
	}

	if len(errs) > 0 {
		return &ValidationError{Errors: errs}
	}
	return nil
}
