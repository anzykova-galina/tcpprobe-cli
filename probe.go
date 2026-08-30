package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

// Target is one host:port entry from the targets file.
type Target struct {
	Addr string
	Line int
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
