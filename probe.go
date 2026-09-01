package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// Target is one host:port entry from the targets file.
type Target struct {
	Addr string
	Line int
}

// Result records the outcome of a single connection attempt.
type Result struct {
	Target   Target
	Duration time.Duration
	Err      error
}

// OK reports whether the attempt completed without a dial error.
func (r Result) OK() bool {
	return r.Err == nil
}

// LoadTargets reads targets from r with a streaming scanner. Blank lines and
// lines beginning with '#' are skipped. Entries without a port get defaultPort
// unless it is empty, in which case they are rejected.
func LoadTargets(r io.Reader, defaultPort string) ([]Target, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var targets []Target
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		addr := text
		if _, _, err := net.SplitHostPort(addr); err != nil {
			if defaultPort == "" {
				return nil, fmt.Errorf("line %d: %q has no port", line, text)
			}
			addr = net.JoinHostPort(text, defaultPort)
		}
		targets = append(targets, Target{Addr: addr, Line: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read targets: %w", err)
	}
	if len(targets) == 0 {
		return nil, errors.New("no targets found in input")
	}
	return targets, nil
}

// Probe dials target once and reports how long the TCP handshake took.
func Probe(target Target, timeout time.Duration) Result {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", target.Addr, timeout)
	elapsed := time.Since(start)
	if err != nil {
		return Result{Target: target, Duration: elapsed, Err: err}
	}
	_ = conn.Close()
	return Result{Target: target, Duration: elapsed}
}

// Run probes every target with at most workers goroutines in flight.
func Run(targets []Target, workers int, timeout time.Duration) []Result {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan Target)
	results := make(chan Result)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobs {
				results <- Probe(target, timeout)
			}
		}()
	}

	go func() {
		for _, target := range targets {
			jobs <- target
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	out := make([]Result, 0, len(targets))
	for result := range results {
		out = append(out, result)
	}
	return out
}
