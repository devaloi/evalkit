package compare

import (
	"context"
	"testing"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/suite"
)

func TestCompareTwoProviders(t *testing.T) {
	s := &suite.Suite{
		Name:   "compare-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world"},
			{Name: "case-2", Prompt: "foo", Expected: "bar"},
		},
	}

	providerA := provider.NewMock(map[string]string{
		"hello": "world",
		"foo":   "bar",
	})
	providerB := provider.NewMock(map[string]string{
		"hello": "world",
		"foo":   "wrong",
	})

	providers := []ProviderModel{
		{Provider: providerA, Model: "model-a"},
		{Provider: providerB, Model: "model-b"},
	}

	result, err := Run(context.Background(), s, providers, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.SuiteName != "compare-suite" {
		t.Errorf("expected suite name 'compare-suite', got %q", result.SuiteName)
	}
	if len(result.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result.Results))
	}

	resultA := result.Results["mock:model-a"]
	if resultA.PassCount != 2 {
		t.Errorf("provider A: expected 2 pass, got %d", resultA.PassCount)
	}

	resultB := result.Results["mock:model-b"]
	if resultB.PassCount != 1 {
		t.Errorf("provider B: expected 1 pass, got %d", resultB.PassCount)
	}
}

func TestCompareParallel(t *testing.T) {
	s := &suite.Suite{
		Name:   "compare-parallel",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "a", Expected: "b"},
		},
	}

	p := provider.NewMock(map[string]string{"a": "b"})
	providers := []ProviderModel{
		{Provider: p, Model: "m1"},
	}

	result, err := Run(context.Background(), s, providers, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Results["mock:m1"].PassCount != 1 {
		t.Error("expected 1 pass")
	}
}
