package scorer

import "strings"

// Exact scores 1.0 for exact match (trimmed, case-insensitive), 0.0 otherwise.
type Exact struct{}

func (e *Exact) Name() string { return "exact" }

func (e *Exact) Score(expected, actual string) (float64, error) {
	if strings.EqualFold(strings.TrimSpace(expected), strings.TrimSpace(actual)) {
		return 1.0, nil
	}
	return 0.0, nil
}
