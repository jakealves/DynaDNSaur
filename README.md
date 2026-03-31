# DynaDNSaur
A fierce, flexible, and fun dynamic DNS updater.

## Overview

DynaDNSaur detects your machine's current public IP address and sends a configurable HTTP request to update a DNS record whenever the IP changes. It is provider-agnostic — any DNS provider reachable via HTTP can be supported through a YAML config file.

Current capabilities:

- Fetches the public IP from a configurable URL.
- Renders the IP into a configurable body template (`{{ip}}`).
- Sends an HTTP request with configurable method, URL, headers, query params, and body.
- Expands `${ENV_VAR}` references in the config so secrets stay out of files.
- Validates configuration at startup with clear error messages.

Planned next steps:

- Last-known-IP persistence (skip update when IP has not changed)
- File logging with rotation
- Retry / backoff
- Docker and systemd support

## Configuration

Configuration is loaded from a YAML file. Pass the path with `-config` (defaults to `config.yaml`):

```bash
go run ./cmd -config /etc/dynadnsaur/config.yaml
```

### Config fields

| Field | Required | Default | Description |
|---|---|---|---|
| `ip_source_url` | yes | — | URL that returns the current public IP as plain text |
| `update_method` | yes | — | HTTP method for the DNS update (`PUT`, `POST`, etc.) |
| `update_url` | yes | — | Full URL of the DNS update endpoint |
| `headers` | no | — | Map of HTTP headers; values support `${ENV_VAR}` |
| `query_params` | no | — | Map of URL query parameters |
| `body_template` | no | — | Request body; `{{ip}}` is replaced with the current IP |
| `success_code` | no | `200` | Expected HTTP status code for a successful update |
| `check_interval` | no | `5m` | How often to check for an IP change (Go duration) |
| `timeout` | no | `15s` | HTTP request timeout (Go duration) |
| `log_file` | no | stdout | Path to log file |

Secrets should be stored in environment variables and referenced as `${VAR_NAME}` in the config.

## Provider Examples

### Spaceship

Spaceship exposes a REST API for DNS management. See [`examples/spaceship.yaml`](examples/spaceship.yaml) for a ready-to-use config.

```yaml
update_method: "PUT"
update_url: "https://spaceship.dev/api/v1/dns/records/example.com"
headers:
  X-API-Key: "${SPACESHIP_API_KEY}"
  X-API-Secret: "${SPACESHIP_API_SECRET}"
body_template: '{"force":true,"items":[{"type":"A","address":"{{ip}}","name":"@","ttl":3600}]}'
success_code: 204
```

Set `SPACESHIP_API_KEY` and `SPACESHIP_API_SECRET` in your environment before running. Replace `example.com` with your domain and `"@"` with a subdomain label if needed.

API reference: https://docs.spaceship.dev/#tag/DNS-records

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
cmd/              — application entrypoint
examples/         — ready-to-use provider config examples
internal/config/  — config loading, validation, env var expansion
internal/ip/      — public IP detection
internal/updater/ — request building and HTTP execution
```
