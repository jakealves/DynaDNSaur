# DynaDNSaur
A fierce, flexible, and fun dynamic DNS updater.

## Current Status

**Initial happy-path implementation.**

This is the first working end-to-end version of DynaDNSaur. It:

- Fetches the machine's current public IP from a configurable URL (`https://api.ipify.org` by default).
- Renders that IP into a configurable body template (`{"ip":"{{ip}}"}`).
- Sends an HTTP `PUT` request to a configurable endpoint.
- Logs the flow to stdout.

Configuration is currently hardcoded in `cmd/main.go`. Future steps will add:

- File-based config loading (YAML)
- Last-known-IP persistence (skip update when IP has not changed)
- Provider profiles
- File logging with rotation
- Environment variable substitution for secrets
- Retry / backoff
- Docker and systemd support

## Usage

```bash
go run ./cmd
```

Example output:

```
2026/03/30 22:36:24 DynaDNSaur starting
2026/03/30 22:36:24 IP source: https://api.ipify.org
2026/03/30 22:36:24 Update endpoint: PUT https://httpbin.org/put
2026/03/30 22:36:24 Detected public IP: 1.2.3.4
2026/03/30 22:36:24 DNS update succeeded
```

## Development

```bash
# Run tests
go test ./...

# Format
go fmt ./...

# Vet
go vet ./...

# Build binary
go build -o bin/dynadnsaur ./cmd
```

## Package Layout

```
cmd/            — application entrypoint
internal/ip/    — public IP detection
internal/updater/ — request building and HTTP execution
```
