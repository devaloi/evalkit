package compare

import (
	"context"
	"fmt"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/report"
	"github.com/devaloi/evalkit/internal/runner"
	"github.com/devaloi/evalkit/internal/suite"
)

// ProviderModel pairs a provider with a specific model.
type ProviderModel struct {
	Provider provider.Provider
	Model    string
}

// Key returns a unique identifier for this provider+model pair.
func (pm ProviderModel) Key() string {
	return fmt.Sprintf("%s:%s", pm.Provider.Name(), pm.Model)
}

// Run executes the same suite across multiple providers and collects comparison results.
func Run(ctx context.Context, s *suite.Suite, providers []ProviderModel, concurrency int) (*report.ComparisonResult, error) {
	result := &report.ComparisonResult{
		SuiteName: s.Name,
		Results:   make(map[string]report.SuiteResult),
	}

	for _, pm := range providers {
		// Override suite model for this provider
		suiteCopy := *s
		suiteCopy.Model = pm.Model

		var sr *report.SuiteResult
		var err error
		if concurrency > 1 {
			sr, err = runner.RunParallel(ctx, &suiteCopy, pm.Provider, concurrency, nil)
		} else {
			sr, err = runner.RunSequential(ctx, &suiteCopy, pm.Provider)
		}
		if err != nil {
			return nil, fmt.Errorf("provider %s: %w", pm.Key(), err)
		}

		result.Results[pm.Key()] = *sr
	}

	return result, nil
}
