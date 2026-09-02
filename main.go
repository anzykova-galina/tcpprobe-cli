package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const defaultPort = "443"

// Config holds the options for a single probe run.
type Config struct {
	TargetsPath string
	Workers     int
	Timeout     time.Duration
	DefaultPort string
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "tcpprobe:", err)
		os.Exit(1)
	}
}

// run wires flag parsing, target loading and the probe pool together.
func run(args []string, stdout, stderr io.Writer) error {
	cfg, err := ParseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	file, err := os.Open(cfg.TargetsPath)
	if err != nil {
		return fmt.Errorf("open targets: %w", err)
	}
	defer file.Close()

	targets, err := LoadTargets(file, cfg.DefaultPort)
	if err != nil {
		return err
	}

	results := Run(targets, cfg.Workers, cfg.Timeout)
	WriteResults(stdout, results)
	return nil
}

// ParseFlags reads CLI options and validates them before any dialing happens.
func ParseFlags(args []string, stderr io.Writer) (Config, error) {
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var cfg Config
	fs.IntVar(&cfg.Workers, "workers", 16, "concurrent connection attempts (1-512)")
	fs.DurationVar(&cfg.Timeout, "timeout", 2*time.Second, "dial timeout per attempt")
	fs.StringVar(&cfg.DefaultPort, "default-port", defaultPort, "port used when a target omits one")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: tcpprobe [flags] targets.txt")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.Workers < 1 || cfg.Workers > 512 {
		return Config{}, errors.New("workers must be between 1 and 512")
	}
	if cfg.Timeout <= 0 {
		return Config{}, errors.New("timeout must be positive")
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return Config{}, errors.New("expected exactly one targets file")
	}

	cfg.TargetsPath = filepath.Clean(fs.Arg(0))
	return cfg, nil
}
