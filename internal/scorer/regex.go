package scorer

import (
	"fmt"
	"regexp"
)

// Regex scores 1.0 if actual matches the expected regex pattern, 0.0 otherwise.
type Regex struct{}

func (r *Regex) Name() string { return "regex" }

func (r *Regex) Score(expected, actual string) (float64, error) {
	re, err := regexp.Compile(expected)
	if err != nil {
		return 0, fmt.Errorf("regex scorer: invalid pattern %q: %w", expected, err)
	}
	if re.MatchString(actual) {
		return 1.0, nil
	}
	return 0.0, nil
}
