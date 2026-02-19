package report

import "time"

// CaseResult holds the result of a single test case evaluation.
type CaseResult struct {
	Name     string        `json:"name"`
	Prompt   string        `json:"prompt"`
	Expected string        `json:"expected"`
	Actual   string        `json:"actual"`
	Score    float64       `json:"score"`
	Pass     bool          `json:"pass"`
	Latency  time.Duration `json:"latency"`
	Error    string        `json:"error,omitempty"`
}

// SuiteResult holds the aggregate results of running a suite.
type SuiteResult struct {
	SuiteName    string        `json:"suite_name"`
	Provider     string        `json:"provider"`
	Model        string        `json:"model"`
	Cases        []CaseResult  `json:"cases"`
	TotalCases   int           `json:"total_cases"`
	PassCount    int           `json:"pass_count"`
	FailCount    int           `json:"fail_count"`
	MeanScore    float64       `json:"mean_score"`
	TotalLatency time.Duration `json:"total_latency"`
}

// ComparisonResult holds side-by-side results from multiple providers.
type ComparisonResult struct {
	SuiteName string                 `json:"suite_name"`
	Results   map[string]SuiteResult `json:"results"`
}
