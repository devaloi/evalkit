package runner

import (
	"context"
	"testing"
	"time"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/suite"
)

func TestRunSequentialAllPass(t *testing.T) {
	s := &suite.Suite{
		Name:   "test-suite",
		Model:  "test-model",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world"},
			{Name: "case-2", Prompt: "foo", Expected: "bar"},
		},
	}
	p := provider.NewMock(map[string]string{
		"hello": "world",
		"foo":   "bar",
	})

	result, err := RunSequential(context.Background(), s, p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCases != 2 {
		t.Errorf("expected 2 cases, got %d", result.TotalCases)
	}
	if result.PassCount != 2 {
		t.Errorf("expected 2 pass, got %d", result.PassCount)
	}
	if result.MeanScore != 1.0 {
		t.Errorf("expected mean score 1.0, got %f", result.MeanScore)
	}
}

func TestRunSequentialSomeFail(t *testing.T) {
	s := &suite.Suite{
		Name:   "test-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world"},
			{Name: "case-2", Prompt: "foo", Expected: "baz"},
		},
	}
	p := provider.NewMock(map[string]string{
		"hello": "world",
		"foo":   "bar",
	})

	result, err := RunSequential(context.Background(), s, p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.PassCount != 1 {
		t.Errorf("expected 1 pass, got %d", result.PassCount)
	}
	if result.FailCount != 1 {
		t.Errorf("expected 1 fail, got %d", result.FailCount)
	}
}

func TestRunSequentialProviderError(t *testing.T) {
	s := &suite.Suite{
		Name:   "test-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "unknown", Expected: "world"},
		},
	}
	p := provider.NewMock(map[string]string{})

	result, err := RunSequential(context.Background(), s, p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Cases[0].Error == "" {
		t.Error("expected error in case result")
	}
	if result.Cases[0].Pass {
		t.Error("expected case to fail")
	}
}

func TestRunSequentialWithCaseScorer(t *testing.T) {
	s := &suite.Suite{
		Name:   "test-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world", Scorer: "contains"},
		},
	}
	p := provider.NewMock(map[string]string{
		"hello": "hello world foo",
	})

	result, err := RunSequential(context.Background(), s, p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Cases[0].Pass {
		t.Error("expected case to pass with contains scorer")
	}
}

func TestRunSequentialLatency(t *testing.T) {
	s := &suite.Suite{
		Name:   "test-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world"},
		},
	}
	p := provider.NewMock(map[string]string{"hello": "world"})

	result, err := RunSequential(context.Background(), s, p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalLatency < 0 {
		t.Error("expected non-negative latency")
	}
	if result.Cases[0].Latency < time.Duration(0) {
		t.Error("expected non-negative case latency")
	}
}
