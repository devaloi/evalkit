package runner

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/suite"
)

func TestRunParallelAllPass(t *testing.T) {
	s := &suite.Suite{
		Name:   "parallel-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "hello", Expected: "world"},
			{Name: "case-2", Prompt: "foo", Expected: "bar"},
			{Name: "case-3", Prompt: "ping", Expected: "pong"},
		},
	}
	p := provider.NewMock(map[string]string{
		"hello": "world",
		"foo":   "bar",
		"ping":  "pong",
	})

	result, err := RunParallel(context.Background(), s, p, 2, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.PassCount != 3 {
		t.Errorf("expected 3 pass, got %d", result.PassCount)
	}
}

func TestRunParallelProgress(t *testing.T) {
	s := &suite.Suite{
		Name:   "progress-suite",
		Scorer: "exact",
		Cases: []suite.TestCase{
			{Name: "case-1", Prompt: "a", Expected: "b"},
			{Name: "case-2", Prompt: "c", Expected: "d"},
		},
	}
	p := provider.NewMock(map[string]string{"a": "b", "c": "d"})

	var progressCount atomic.Int32
	progress := func(completed, total int) {
		progressCount.Add(1)
	}

	_, err := RunParallel(context.Background(), s, p, 5, progress)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if progressCount.Load() != 2 {
		t.Errorf("expected 2 progress calls, got %d", progressCount.Load())
	}
}

func TestRunParallelTimeout(t *testing.T) {
	s := &suite.Suite{
		Name:           "timeout-suite",
		Scorer:         "exact",
		TimeoutPerCase: 50 * time.Millisecond,
		Cases: []suite.TestCase{
			{Name: "slow-case", Prompt: "slow", Expected: "response"},
		},
	}

	// Use a provider that checks context cancellation
	slowProvider := &slowMockProvider{delay: 500 * time.Millisecond}

	result, err := RunParallel(context.Background(), s, slowProvider, 1, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Cases[0].Error == "" {
		t.Error("expected error for timed out case")
	}
}

func TestRunParallelConcurrencyLimit(t *testing.T) {
	s := &suite.Suite{
		Name:   "concurrency-suite",
		Scorer: "exact",
		Cases:  make([]suite.TestCase, 10),
	}
	responses := make(map[string]string)
	for i := range 10 {
		prompt := string(rune('a' + i))
		s.Cases[i] = suite.TestCase{Name: prompt, Prompt: prompt, Expected: prompt}
		responses[prompt] = prompt
	}
	p := provider.NewMock(responses)

	result, err := RunParallel(context.Background(), s, p, 3, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalCases != 10 {
		t.Errorf("expected 10 cases, got %d", result.TotalCases)
	}
}

type slowMockProvider struct {
	delay time.Duration
}

func (s *slowMockProvider) Name() string { return "slow-mock" }

func (s *slowMockProvider) Complete(ctx context.Context, _ string, _ string) (string, error) {
	select {
	case <-time.After(s.delay):
		return "response", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
