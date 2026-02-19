package scorer

import "strings"

// Contains scores 1.0 if expected is a substring of actual, 0.0 otherwise.
type Contains struct{}

func (c *Contains) Name() string { return "contains" }

func (c *Contains) Score(expected, actual string) (float64, error) {
	if strings.Contains(
		strings.ToLower(strings.TrimSpace(actual)),
		strings.ToLower(strings.TrimSpace(expected)),
	) {
		return 1.0, nil
	}
	return 0.0, nil
}
