package runner

import (
	"context"
	"sync"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/report"
	"github.com/devaloi/evalkit/internal/suite"
	"golang.org/x/sync/errgroup"
)

// ProgressFunc is called after each case completes.
type ProgressFunc func(completed, total int)

// RunParallel executes a suite with bounded concurrency.
func RunParallel(ctx context.Context, s *suite.Suite, p provider.Provider, concurrency int, progress ProgressFunc) (*report.SuiteResult, error) {
	if concurrency <= 0 {
		concurrency = 5
	}

	result := &report.SuiteResult{
		SuiteName: s.Name,
		Provider:  p.Name(),
		Model:     s.Model,
		Cases:     make([]report.CaseResult, len(s.Cases)),
	}

	sem := make(chan struct{}, concurrency)
	g, gctx := errgroup.WithContext(ctx)

	var mu sync.Mutex
	completed := 0

	for i, tc := range s.Cases {
		g.Go(func() error {
			sem <- struct{}{}
			defer func() { <-sem }()

			var caseCtx context.Context
			var cancel context.CancelFunc
			if s.TimeoutPerCase > 0 {
				caseCtx, cancel = context.WithTimeout(gctx, s.TimeoutPerCase)
			} else {
				caseCtx, cancel = context.WithCancel(gctx)
			}
			defer cancel()

			cr, err := runCase(caseCtx, s, tc, p)
			if err != nil {
				return err
			}

			result.Cases[i] = *cr

			if progress != nil {
				mu.Lock()
				completed++
				progress(completed, len(s.Cases))
				mu.Unlock()
			}

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	computeAggregates(result)
	return result, nil
}
