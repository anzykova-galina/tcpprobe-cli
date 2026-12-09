package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseFlagsPrintsUsageOnHelp(t *testing.T) {
	var stderr bytes.Buffer
	if _, err := ParseFlags([]string{"-h"}, &stderr); err == nil {
		t.Fatal("expected an error for the help flag")
	}
	if !strings.Contains(stderr.String(), "usage: tcpprobe") {
		t.Fatalf("missing usage text: %q", stderr.String())
	}
}

func TestLoadTargetsRejectsBareHostWithoutDefaultPort(t *testing.T) {
	if _, err := LoadTargets(strings.NewReader("scheduler-a\n"), ""); err == nil {
		t.Fatal("expected an error for a host without a port")
	}
}

func TestFormatDurationRoundsToMilliseconds(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "0ms"},
		{1500 * time.Microsecond, "1.5ms"},
		{20 * time.Millisecond, "20.0ms"},
	}
	for _, tc := range cases {
		if got := FormatDuration(tc.in); got != tc.want {
			t.Fatalf("FormatDuration(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
