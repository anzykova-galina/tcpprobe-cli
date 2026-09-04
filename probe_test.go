package main

import (
	"bytes"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestLoadTargetsSkipsBlankAndComments(t *testing.T) {
	input := "# fleet\n\nscheduler-a:443\n  10.0.0.5:22  \n"
	targets, err := LoadTargets(strings.NewReader(input), "443")
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2", len(targets))
	}
	if targets[0].Addr != "scheduler-a:443" || targets[0].Line != 3 {
		t.Fatalf("unexpected first target: %+v", targets[0])
	}
	if targets[1].Addr != "10.0.0.5:22" || targets[1].Line != 4 {
		t.Fatalf("unexpected second target: %+v", targets[1])
	}
}

func TestLoadTargetsAppliesDefaultPort(t *testing.T) {
	targets, err := LoadTargets(strings.NewReader("scheduler-b\n"), "8080")
	if err != nil {
		t.Fatalf("LoadTargets: %v", err)
	}
	if targets[0].Addr != "scheduler-b:8080" {
		t.Fatalf("Addr = %q, want scheduler-b:8080", targets[0].Addr)
	}
}

func TestLoadTargetsRejectsEmptyInput(t *testing.T) {
	if _, err := LoadTargets(strings.NewReader("# nothing here\n"), "443"); err == nil {
		t.Fatal("expected an error for an empty target list")
	}
}

func TestPercentileNearestRank(t *testing.T) {
	sorted := []time.Duration{
		1 * time.Millisecond,
		2 * time.Millisecond,
		3 * time.Millisecond,
		4 * time.Millisecond,
	}
	cases := []struct {
		p    int
		want time.Duration
	}{
		{0, 1 * time.Millisecond},
		{50, 2 * time.Millisecond},
		{95, 4 * time.Millisecond},
		{100, 4 * time.Millisecond},
	}
	for _, tc := range cases {
		if got := Percentile(sorted, tc.p); got != tc.want {
			t.Fatalf("Percentile(%d) = %v, want %v", tc.p, got, tc.want)
		}
	}
	if got := Percentile(nil, 50); got != 0 {
		t.Fatalf("Percentile(nil) = %v, want 0", got)
	}
}

func TestSummarizeCountsFailures(t *testing.T) {
	results := []Result{
		{Target: Target{Addr: "a:1"}, Duration: 2 * time.Millisecond},
		{Target: Target{Addr: "b:2"}, Duration: 6 * time.Millisecond},
		{Target: Target{Addr: "c:3"}, Err: io.EOF},
	}
	summary := Summarize(results)
	if summary.Total != 3 || summary.OK != 2 || summary.Failed != 1 {
		t.Fatalf("unexpected counts: %+v", summary)
	}
	if summary.P50 != 2*time.Millisecond || summary.Slowest != 6*time.Millisecond {
		t.Fatalf("unexpected latencies: %+v", summary)
	}
}

func TestProbeOpenPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	result := Probe(Target{Addr: listener.Addr().String()}, time.Second)
	if !result.OK() {
		t.Fatalf("probe failed: %v", result.Err)
	}
	if result.Duration <= 0 {
		t.Fatalf("duration = %v, want a positive value", result.Duration)
	}
}

func TestRunProbesEveryTarget(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	addr := listener.Addr().String()
	targets := []Target{{Addr: addr}, {Addr: addr}, {Addr: addr}}
	results := Run(targets, 2, time.Second)
	if len(results) != len(targets) {
		t.Fatalf("got %d results, want %d", len(results), len(targets))
	}
	for _, result := range results {
		if !result.OK() {
			t.Fatalf("probe %s failed: %v", result.Target.Addr, result.Err)
		}
	}
}

func TestWriteResultsIncludesSummary(t *testing.T) {
	var buf bytes.Buffer
	WriteResults(&buf, []Result{
		{Target: Target{Addr: "a:1"}, Duration: 3 * time.Millisecond},
		{Target: Target{Addr: "b:2"}, Err: io.EOF},
	})
	out := buf.String()
	for _, want := range []string{"ok    a:1", "fail  b:2", "2 targets, 1 ok, 1 failed", "p50 3.0ms"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestParseFlagsValidation(t *testing.T) {
	var errBuf bytes.Buffer
	if _, err := ParseFlags([]string{"--workers", "0", "t.txt"}, &errBuf); err == nil {
		t.Fatal("expected an error for zero workers")
	}
	if _, err := ParseFlags([]string{"--timeout", "0s", "t.txt"}, &errBuf); err == nil {
		t.Fatal("expected an error for a zero timeout")
	}
	if _, err := ParseFlags(nil, &errBuf); err == nil {
		t.Fatal("expected an error when no targets file is given")
	}

	cfg, err := ParseFlags([]string{"--workers", "4", "--default-port", "80", "hosts.txt"}, &errBuf)
	if err != nil {
		t.Fatalf("ParseFlags: %v", err)
	}
	if cfg.Workers != 4 || cfg.DefaultPort != "80" || cfg.TargetsPath != "hosts.txt" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
