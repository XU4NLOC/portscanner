# portscanner

A fast, concurrent TCP port scanner built with Go. Uses a goroutine worker pool to scan hundreds of ports simultaneously — turning a ~100 second sequential scan into under 2 seconds.

---

## Demo

```bash
$ portscanner -host scanme.nmap.org -start 1 -end 1024

Scanning scanme.nmap.org (ports 1-1024) with 100 workers...
[OPEN] port 22    — ssh
[OPEN] port 80    — http
[OPEN] port 443   — https

Scan complete. 3 open port(s) found in 1.24s
```

---

## Features

- Concurrent scanning via a goroutine worker pool
- Configurable number of workers, port range, and timeout
- Well-known port name resolution (ssh, http, postgresql, redis, etc.)
- Results sorted by port number
- Elapsed time reporting

---

## Installation

**Requirements:** Go 1.22+

```bash
git clone https://github.com/yourusername/portscanner.git
cd portscanner
go install .
```

Make sure your Go binary path is in your PATH:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

---

## Usage

```bash
# Scan default range (ports 1-1024) on localhost
portscanner -host localhost

# Scan a remote host with custom range
portscanner -host scanme.nmap.org -start 1 -end 1024

# Full scan with more workers for speed
portscanner -host scanme.nmap.org -start 1 -end 65535 -workers 500

# Custom timeout per port (milliseconds)
portscanner -host scanme.nmap.org -timeout 500
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `-host` | `localhost` | Target host to scan |
| `-start` | `1` | Start port |
| `-end` | `1024` | End port |
| `-workers` | `100` | Number of concurrent goroutines |
| `-timeout` | `200` | Timeout per port in milliseconds |

---

## How It Works

The scanner uses a classic worker pool pattern:

```
main goroutine
    │
    ├── spawns N worker goroutines     (all listening on `jobs` channel)
    ├── sends port numbers → jobs channel
    └── waits via WaitGroup → closes results channel → collects open ports
```

- **Goroutines** — one lightweight thread per worker, all probing ports concurrently
- **Channels** — `jobs` channel distributes ports to workers; `results` channel collects outcomes
- **sync.WaitGroup** — blocks until every worker has finished before results are processed

Sequential scan of 1024 ports at 100ms timeout = ~100 seconds.
Same scan with 100 workers = ~1–2 seconds.

---

## Project Structure

```
portscanner/
├── main.go            # CLI flags and entry point
├── scanner/
│   └── scanner.go     # Worker pool, goroutines, channels, results
└── ports/
    └── ports.go       # Well-known port name lookup table
```

---

## Legal & Ethical Use

Only scan hosts you own or have explicit permission to scan. Unauthorized port scanning may be illegal in your jurisdiction.

---

## Motivation

Third project in my Go learning path. This project is specifically about Go's concurrency primitives — goroutines, channels, and sync.WaitGroup — and how they combine to build high-performance network tooling.

Previous projects:
- [taskmanager](https://github.com/yourusername/taskmanager) — CLI task manager with Cobra
- [budgettracker](https://github.com/yourusername/budgettracker) — REST API with PostgreSQL

Next: URL Shortener — full backend stack with authentication.
