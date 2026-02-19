package suite

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Suite represents an evaluation suite loaded from YAML.
type Suite struct {
	Name           string        `yaml:"name"`
	Description    string        `yaml:"description"`
	Provider       string        `yaml:"provider"`
	Model          string        `yaml:"model"`
	Scorer         string        `yaml:"scorer"`
	TimeoutPerCase time.Duration `yaml:"timeout_per_case"`
	Cases          []TestCase    `yaml:"cases"`
}

// TestCase represents a single evaluation test case.
type TestCase struct {
	Name           string      `yaml:"name"`
	Prompt         string      `yaml:"prompt"`
	Expected       string      `yaml:"expected"`
	ExpectedSchema interface{} `yaml:"expected_schema"`
	Scorer         string      `yaml:"scorer"`
}

// LoadFile parses a suite from a YAML file path.
func LoadFile(path string) (*Suite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading suite file: %w", err)
	}
	return Load(data)
}

// Load parses a suite from YAML bytes.
func Load(data []byte) (*Suite, error) {
	var s Suite
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing suite YAML: %w", err)
	}
	return &s, nil
}
