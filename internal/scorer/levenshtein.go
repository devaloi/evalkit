package scorer

import (
	lev "github.com/agnivade/levenshtein"
)

// Levenshtein scores based on normalized edit distance: 1 - (distance / max_length).
type Levenshtein struct{}

func (l *Levenshtein) Name() string { return "levenshtein" }

func (l *Levenshtein) Score(expected, actual string) (float64, error) {
	if expected == "" && actual == "" {
		return 1.0, nil
	}
	dist := lev.ComputeDistance(expected, actual)
	maxLen := len(expected)
	if len(actual) > maxLen {
		maxLen = len(actual)
	}
	if maxLen == 0 {
		return 1.0, nil
	}
	return 1.0 - float64(dist)/float64(maxLen), nil
}
