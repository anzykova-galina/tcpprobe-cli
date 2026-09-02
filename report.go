package main

import (
	"fmt"
	"io"
	"sort"
	"time"
)

// Summary aggregates counts and latency percentiles for one run.
type Summary struct {
	Total   int
	OK      int
	Failed  int
	P50     time.Duration
	P95     time.Duration
	Fastest time.Duration
	Slowest time.Duration
}

// Summarize counts successes and failures and sorts successful latencies.
func Summarize(results []Result) Summary {
	summary := Summary{Total: len(results)}
	latencies := make([]time.Duration, 0, len(results))
	for _, result := range results {
		if !result.OK() {
			summary.Failed++
			continue
		}
		summary.OK++
		latencies = append(latencies, result.Duration)
	}
	if len(latencies) == 0 {
		return summary
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	summary.Fastest = latencies[0]
	summary.Slowest = latencies[len(latencies)-1]
	summary.P50 = Percentile(latencies, 50)
	summary.P95 = Percentile(latencies, 95)
	return summary
}

// Percentile returns the nearest-rank percentile of a sorted slice.
func Percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}

	rank := (p*len(sorted) + 99) / 100
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

// WriteResults prints one line per target followed by the summary block.
func WriteResults(w io.Writer, results []Result) {
	for _, result := range results {
		if result.OK() {
			fmt.Fprintf(w, "ok    %-28s %s\n", result.Target.Addr, FormatDuration(result.Duration))
			continue
		}
		fmt.Fprintf(w, "fail  %-28s %s\n", result.Target.Addr, result.Err)
	}

	summary := Summarize(results)
	fmt.Fprintf(w, "\n%d targets, %d ok, %d failed\n", summary.Total, summary.OK, summary.Failed)
	if summary.OK == 0 {
		return
	}
	fmt.Fprintf(w, "connect latency: p50 %s, p95 %s, min %s, max %s\n",
		FormatDuration(summary.P50), FormatDuration(summary.P95),
		FormatDuration(summary.Fastest), FormatDuration(summary.Slowest))
}

// FormatDuration renders a duration in milliseconds with one decimal.
func FormatDuration(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}
	return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
}
