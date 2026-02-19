package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/devaloi/evalkit/internal/provider"
	"github.com/devaloi/evalkit/internal/report"
	"github.com/devaloi/evalkit/internal/scorer"
	"github.com/devaloi/evalkit/internal/suite"
)

// RunSequential executes a suite sequentially and returns the results.
func RunSequential(ctx context.Context, s *suite.Suite, p provider.Provider) (*report.SuiteResult, error) {
	result := &report.SuiteResult{
		SuiteName: s.Name,
		Provider:  p.Name(),
		Model:     s.Model,
	}

	for _, tc := range s.Cases {
		cr, err := runCase(ctx, s, tc, p)
		if err != nil {
			return nil, err
		}
		result.Cases = append(result.Cases, *cr)
	}

	computeAggregates(result)
	return result, nil
}

func runCase(ctx context.Context, s *suite.Suite, tc suite.TestCase, p provider.Provider) (*report.CaseResult, error) {
	scorerName := tc.Scorer
	if scorerName == "" {
		scorerName = s.Scorer
	}
	if scorerName == "" {
		scorerName = "exact"
	}

	sc, err := scorer.Get(scorerName)
	if err != nil {
		return nil, fmt.Errorf("case %q: %w", tc.Name, err)
	}

	start := time.Now()
	actual, err := p.Complete(ctx, tc.Prompt, s.Model)
	latency := time.Since(start)

	cr := &report.CaseResult{
		Name:     tc.Name,
		Prompt:   tc.Prompt,
		Expected: tc.Expected,
		Latency:  latency,
	}

	if err != nil {
		cr.Error = err.Error()
		cr.Score = 0
		cr.Pass = false
		return cr, nil
	}

	cr.Actual = actual

	// For json_schema scorer, use the expected schema as the "expected" for scoring
	expected := tc.Expected
	if scorerName == "json_schema" && tc.ExpectedSchema != nil {
		schemaBytes, marshalErr := marshalSchema(tc.ExpectedSchema)
		if marshalErr != nil {
			return nil, fmt.Errorf("case %q: marshal schema: %w", tc.Name, marshalErr)
		}
		expected = string(schemaBytes)
	}

	score, err := sc.Score(expected, actual)
	if err != nil {
		cr.Error = err.Error()
		cr.Score = 0
		cr.Pass = false
		return cr, nil
	}

	cr.Score = score
	cr.Pass = score >= 0.5
	return cr, nil
}

func marshalSchema(schema interface{}) ([]byte, error) {
	return json.Marshal(schema)
}

func computeAggregates(result *report.SuiteResult) {
	result.TotalCases = len(result.Cases)
	var totalScore float64
	for _, c := range result.Cases {
		totalScore += c.Score
		result.TotalLatency += c.Latency
		if c.Pass {
			result.PassCount++
		} else {
			result.FailCount++
		}
	}
	if result.TotalCases > 0 {
		result.MeanScore = totalScore / float64(result.TotalCases)
	}
}
