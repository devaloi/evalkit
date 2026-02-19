package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func sampleResult() *SuiteResult {
	return &SuiteResult{
		SuiteName:    "test-suite",
		Provider:     "mock",
		Model:        "test-model",
		TotalCases:   2,
		PassCount:    1,
		FailCount:    1,
		MeanScore:    0.5,
		TotalLatency: 100 * time.Millisecond,
		Cases: []CaseResult{
			{
				Name:     "case-1",
				Prompt:   "hello",
				Expected: "world",
				Actual:   "world",
				Score:    1.0,
				Pass:     true,
				Latency:  50 * time.Millisecond,
			},
			{
				Name:     "case-2",
				Prompt:   "foo",
				Expected: "bar",
				Actual:   "baz",
				Score:    0.0,
				Pass:     false,
				Latency:  50 * time.Millisecond,
			},
		},
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	result := sampleResult()

	if err := WriteJSON(&buf, result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if parsed["suite_name"] != "test-suite" {
		t.Error("expected suite_name in JSON output")
	}
	if parsed["pass_count"].(float64) != 1 {
		t.Error("expected pass_count=1")
	}
}

func TestWriteComparisonJSON(t *testing.T) {
	var buf bytes.Buffer
	result := &ComparisonResult{
		SuiteName: "compare",
		Results: map[string]SuiteResult{
			"mock:model-a": *sampleResult(),
		},
	}

	if err := WriteComparisonJSON(&buf, result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
}

func TestWriteMarkdown(t *testing.T) {
	var buf bytes.Buffer
	result := sampleResult()

	if err := WriteMarkdown(&buf, result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "test-suite") {
		t.Error("expected suite name in markdown")
	}
	if !strings.Contains(output, "case-1") {
		t.Error("expected case name in markdown")
	}
	if !strings.Contains(output, "✅ Pass") {
		t.Error("expected pass indicator")
	}
	if !strings.Contains(output, "❌ Fail") {
		t.Error("expected fail indicator")
	}
	if !strings.Contains(output, "Mean Score") {
		t.Error("expected summary row")
	}
}

func TestWriteComparisonMarkdown(t *testing.T) {
	var buf bytes.Buffer
	result := &ComparisonResult{
		SuiteName: "compare",
		Results: map[string]SuiteResult{
			"mock:model-a": *sampleResult(),
			"mock:model-b": *sampleResult(),
		},
	}

	if err := WriteComparisonMarkdown(&buf, result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "mock:model-a") {
		t.Error("expected provider A in headers")
	}
	if !strings.Contains(output, "mock:model-b") {
		t.Error("expected provider B in headers")
	}
	if !strings.Contains(output, "Summary") {
		t.Error("expected summary section")
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{500 * time.Microsecond, "500µs"},
		{50 * time.Millisecond, "50ms"},
		{2500 * time.Millisecond, "2.50s"},
	}
	for _, tt := range tests {
		got := formatDuration(tt.d)
		if got != tt.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}
