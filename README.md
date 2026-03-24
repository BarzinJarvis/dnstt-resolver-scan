# dnstt-resolver-scan

Fast 3-phase DNS resolver scanner for [dnstt](https://www.bamsoftware.com/software/dnstt/) tunnels.

Quickly finds which public DNS resolvers can carry dnstt traffic to your server — ranked by latency.

## How It Works

```
Phase 1 → Phase 2 → Phase 3
  UDP         dnstt       E2E
  reach       probe       tunnel
```

| Phase | What it does | How |
|-------|--------------|-----|
| **1** | UDP reachability — does the resolver forward queries for your domain? | Sends a random A query; accepts anything except REFUSED |
| **2** | dnstt probe — can the resolver carry base32-encoded TXT queries? | Sends a dnstt-style encoded TXT query |
| **3** | E2E tunnel test — does a real dnstt session establish? | Runs embedded `dnstt-client` and waits for "begin session" |

## Install

```bash
go install github.com/BarzinJarvis/dnstt-resolver-scan@latest
```

Or build from source:

```bash
git clone https://github.com/BarzinJarvis/dnstt-resolver-scan
cd dnstt-resolver-scan
go build -o dnstt-scan .
```

## Usage

```bash
# Scan built-in seed list (~250 resolvers) through Phase 2
dnstt-scan --domain tunnel.example.com --pubkey <hex> --phase 2

# Use a custom resolver list file
dnstt-scan --domain tunnel.example.com --pubkey <hex> -l resolvers.txt

# Scan a CIDR range
dnstt-scan --domain tunnel.example.com --pubkey <hex> --cidr 8.8.8.0/24

# Full 3-phase E2E test (requires embedded dnstt-client binary)
dnstt-scan --domain tunnel.example.com --pubkey <hex> --phase 3

# Save results to file
dnstt-scan --domain tunnel.example.com --pubkey <hex> --out results.json
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--domain` | *(required)* | Domain served by dnstt-server |
| `--pubkey` | *(required for Phase 2+)* | dnstt-server public key (hex) |
| `--resolvers` | | Comma-separated resolver IPs |
| `-l, --list` | | Text file with one resolver IP per line |
| `--cidr` | | CIDR range to scan (e.g. `8.8.8.0/24`) |
| `--phase` | `3` | Run up to this phase (1, 2, or 3) |
| `--threads` | `100` | Concurrent probe goroutines |
| `--timeout` | `3s` | Per-resolver query timeout |
| `--out` | | Save JSON results to file |
| `--verbose` | | Print verbose output |

## Resolver List File Format

Plain text, one IP per line. Comments and blank lines are ignored:

```
# Google
8.8.8.8
8.8.4.4

# Cloudflare
1.1.1.1
```

## Phase 3 (E2E) Setup

Phase 3 requires embedded `dnstt-client` binaries. To add them:

```bash
make fetch-clients
go build -o dnstt-scan .
```

The `Makefile` downloads prebuilt binaries for Linux/macOS/Windows (amd64 + arm64) into `scanner/clients/`.

## Output

```
🔍 dnstt Resolver Scanner
   Domain:  tunnel.example.com
   Pubkey:  abc123...
   Testing: 247 resolvers | Threads: 100

━━━ Phase 1: UDP Reachability ━━━━━━━━━━━━━━━━
  [████████████████████] 247/247  4s
  ✅ 183 resolvers reached your domain

━━━ Phase 2: dnstt Probe ━━━━━━━━━━━━━━━━━━━━
  [████████████████████] 183/183  3s
  ✅ 97 resolvers can carry dnstt traffic

━━━ RESULTS ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  #    IP                   RTT        E2E
  ──────────────────────────────────────────────────
  1    8.8.8.8              12ms       -          ★ BEST
  2    1.1.1.1              15ms       -
  3    9.9.9.9              18ms       -
```

## License

MIT
