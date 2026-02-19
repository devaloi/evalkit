package report

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// WriteMarkdown writes a SuiteResult as a markdown table.
func WriteMarkdown(w io.Writer, result *SuiteResult) error {
	p := func(format string, args ...interface{}) {
		_, _ = fmt.Fprintf(w, format, args...)
	}
	ln := func(args ...interface{}) {
		_, _ = fmt.Fprintln(w, args...)
	}

	p("# %s\n\n", result.SuiteName)
	p("**Provider:** %s | **Model:** %s\n\n", result.Provider, result.Model)

	ln("| Case | Expected | Actual | Score | Latency | Result |")
	ln("|------|----------|--------|-------|---------|--------|")

	for _, c := range result.Cases {
		status := "✅ Pass"
		if !c.Pass {
			status = "❌ Fail"
		}
		p("| %s | %s | %s | %.2f | %s | %s |\n",
			c.Name,
			truncate(c.Expected, 40),
			truncate(c.Actual, 40),
			c.Score,
			formatDuration(c.Latency),
			status,
		)
	}

	ln()
	p("**Total:** %d cases | **Passed:** %d | **Failed:** %d | **Mean Score:** %.2f | **Total Latency:** %s\n",
		result.TotalCases, result.PassCount, result.FailCount, result.MeanScore, formatDuration(result.TotalLatency))
	return nil
}

// WriteComparisonMarkdown writes a ComparisonResult as a markdown table.
func WriteComparisonMarkdown(w io.Writer, result *ComparisonResult) error {
	p := func(format string, args ...interface{}) {
		_, _ = fmt.Fprintf(w, format, args...)
	}
	ln := func(args ...interface{}) {
		_, _ = fmt.Fprintln(w, args...)
	}

	p("# Comparison: %s\n\n", result.SuiteName)

	keys := sortedKeys(result.Results)

	// Header
	header := "| Case |"
	sep := "|------|"
	for _, k := range keys {
		header += fmt.Sprintf(" %s |", k)
		sep += "--------|"
	}
	ln(header)
	ln(sep)

	if len(keys) == 0 {
		return nil
	}
	first := result.Results[keys[0]]
	for i, c := range first.Cases {
		row := fmt.Sprintf("| %s |", c.Name)
		for _, k := range keys {
			sr := result.Results[k]
			if i < len(sr.Cases) {
				cr := sr.Cases[i]
				status := "✅"
				if !cr.Pass {
					status = "❌"
				}
				row += fmt.Sprintf(" %.2f %s |", cr.Score, status)
			} else {
				row += " - |"
			}
		}
		ln(row)
	}

	ln()
	ln("## Summary")
	ln()
	ln("| Provider | Pass Rate | Mean Score | Total Latency |")
	ln("|----------|-----------|------------|---------------|")
	for _, k := range keys {
		sr := result.Results[k]
		passRate := float64(0)
		if sr.TotalCases > 0 {
			passRate = float64(sr.PassCount) / float64(sr.TotalCases) * 100
		}
		p("| %s | %.0f%% | %.2f | %s |\n",
			k, passRate, sr.MeanScore, formatDuration(sr.TotalLatency))
	}
	return nil
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}

func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dµs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func sortedKeys(m map[string]SuiteResult) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
