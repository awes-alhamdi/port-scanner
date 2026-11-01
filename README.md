# Go Port Scanner

A small, fast, concurrent TCP/UDP port scanner written in Go using **only the standard library**.

> **Legal notice:** only scan systems you own or have explicit permission to test. Unauthorized port scanning can be illegal and may violate terms of service. For safe practice targets, use your own machine (`127.0.0.1`) or [scanme.nmap.org](http://scanme.nmap.org), which allows light scanning.

## Repository layout

- `portscanner v1/`, `portscannerv2/`: earlier versions, kept for reference
- `portscannerv3/`: current version (3.1), documented below

## Features

- TCP connect scanning
- UDP scanning with open / closed / `open|filtered` detection
- Concurrent probes with a configurable limit
- Service name lookup for common ports
- Results sorted by port
- Optional JSON output
- Input validation, and the hostname is resolved once

## Requirements

- Go 1.21 or newer

## Build and run

The scanner has several source files (the ICMP check is split per platform), so run or build the whole package, not just `main.go`:

```bash
go run ./portscannerv3                     # scan 127.0.0.1, TCP ports 1-1024
go build -o portscanner ./portscannerv3    # build a binary
```

## Usage

```bash
# TCP scan of the default range on localhost
go run ./portscannerv3

# Custom range and host
go run ./portscannerv3 -host 192.168.1.10 -start 1 -end 5000

# TCP and UDP together
go run ./portscannerv3 -host 127.0.0.1 -udp

# UDP only
go run ./portscannerv3 -host 127.0.0.1 -tcp=false -udp

# Save results as JSON
go run ./portscannerv3 -json -o results.json
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-host` | `127.0.0.1` | Target hostname or IP |
| `-start` | `1` | First port (1-65535) |
| `-end` | `1024` | Last port (1-65535) |
| `-timeout` | `1000` | Per-probe timeout in milliseconds |
| `-workers` | `100` | Maximum concurrent probes (at least 1) |
| `-tcp` | `true` | Enable TCP scanning |
| `-udp` | `false` | Enable UDP scanning |
| `-json` | `false` | Also save the results as JSON |
| `-o` | `scan_results.json` | JSON output file (used with `-json`) |
