package provider

import (
	"context"
	"fmt"
)

// Mock is a test provider that returns canned responses keyed by prompt.
type Mock struct {
	Responses map[string]string
}

func NewMock(responses map[string]string) *Mock {
	return &Mock{Responses: responses}
}

func (m *Mock) Name() string { return "mock" }

func (m *Mock) Complete(_ context.Context, prompt string, _ string) (string, error) {
	resp, ok := m.Responses[prompt]
	if !ok {
		return "", fmt.Errorf("mock: no response for prompt %q", prompt)
	}
	return resp, nil
}
