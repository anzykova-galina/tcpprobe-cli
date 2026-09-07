# tcpprobe-cli

`tcpprobe` measures TCP connect latency across a list of targets with a bounded
worker pool. Each address is dialed once, results print in completion order, and
the run ends with p50/p95 aggregates.

## Quick start

```
go run . --workers 16 targets.txt
```

```
ok    api.internal:443              4.2ms
ok    db.internal:5432              1.8ms
fail  cache.internal:6379          dial tcp 10.0.0.7:6379: connect: connection refused

3 targets, 2 ok, 1 failed
connect latency: p50 1.8ms, p95 4.2ms, min 1.8ms, max 4.2ms
```

## How it works

- targets stream in through a `bufio.Scanner`, so large files are never held in
  memory as one blob
- blank lines and lines starting with `#` are skipped
- entries without a port fall back to `--default-port` (443 by default)
- `--workers` goroutines pull from a shared job channel, so the process never
  holds more than that many open sockets
- each dial is bounded by `--timeout`; failures are recorded and the run continues

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--workers` | `16` | concurrent dials, 1 to 512 |
| `--timeout` | `2s` | dial timeout per attempt |
| `--default-port` | `443` | port applied to bare hostnames |

## Targets file

```
# cron fleet
scheduler-a.internal
scheduler-b.internal:8080
10.4.2.11:22
```

A file that yields no usable targets is an error and exits with status 1.

## Output

One line per target: `ok` or `fail`, the address padded to 28 columns, then the
handshake duration or the dial error. The trailing block reports totals and
nearest-rank percentiles over successful dials only.

## Project layout

```
main.go     flags, run loop, exit codes
probe.go    target loading, dialing, worker pool
report.go   summary, percentiles, formatting
```

## Development and tests

```
go vet ./...
go test ./...
```

Tests use an ephemeral `net.Listen` socket and never touch the public network.

## Limitations

Latency here is a single handshake sample per target, not a jitter or throughput
measurement. TLS is not negotiated and no payload is sent.

## License

MIT. See [LICENSE](LICENSE).

Source: https://github.com/anzykova-galina/tcpprobe-cli
