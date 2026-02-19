package provider

import "context"

// Provider defines the interface for LLM completions.
type Provider interface {
	Name() string
	Complete(ctx context.Context, prompt string, model string) (string, error)
}
