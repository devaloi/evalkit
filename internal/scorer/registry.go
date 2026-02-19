package scorer

import "fmt"

var registry = map[string]Scorer{
	"exact":       &Exact{},
	"contains":    &Contains{},
	"regex":       &Regex{},
	"levenshtein": &Levenshtein{},
	"json_schema": &JSONSchema{},
}

// Get returns a scorer by name from the registry.
func Get(name string) (Scorer, error) {
	s, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("unknown scorer: %q", name)
	}
	return s, nil
}

// Register adds a scorer to the registry.
func Register(name string, s Scorer) {
	registry[name] = s
}

// Names returns all registered scorer names.
func Names() []string {
	names := make([]string, 0, len(registry))
	for k := range registry {
		names = append(names, k)
	}
	return names
}
