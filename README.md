<p align="center">
  <img src="logo.png" alt="DynaDNSaur" width="200">
</p>

# DynaDNSaur
A fierce, flexible, and fun dynamic DNS updater.

## Overview

DynaDNSaur detects your machine's current public IP address and sends a configurable HTTP request to update a DNS record whenever the IP changes. It is provider-agnostic — any DNS provider reachable via HTTP can be supported through a YAML config file.

- Runs as a long-lived daemon, checking on a configurable interval.
- Persists the last known IP to disk and skips updates when unchanged.
- Retries transient failures with exponential backoff; stops immediately on 4xx errors.
- Expands `${ENV_VAR}` references in config so secrets stay out of files.
- Supports log-file rotation via SIGHUP.
- Ships as a minimal `scratch`-based Docker image.

## Configuration

```bash
dynadnsaur -config /etc/dynadnsaur/config.yaml
```

Defaults to `config.yaml` in the working directory.

### All config fields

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
| `log_file` | no | stdout | Path to log file; receives SIGHUP to reopen after rotation |
| `state_file` | no | — | Path to persist the last known IP across restarts |
| `retry_max` | no | `3` | Maximum retry attempts on transient failures |
| `retry_base_delay` | no | `2s` | Initial delay between retries (doubles each attempt) |
| `retry_max_delay` | no | `60s` | Cap on retry backoff delay |

Secrets should be stored in environment variables and referenced as `${VAR_NAME}` in config values.

## Provider Examples

### Spaceship

See [`examples/spaceship.yaml`](examples/spaceship.yaml) for a complete, annotated example.

```yaml
update_method: "PUT"
update_url: "https://spaceship.dev/api/v1/dns/records/example.com"
headers:
  X-API-Key: "${SPACESHIP_API_KEY}"
  X-API-Secret: "${SPACESHIP_API_SECRET}"
body_template: '{"force":true,"items":[{"type":"A","address":"{{ip}}","name":"@","ttl":3600}]}'
success_code: 204
```

Export `SPACESHIP_API_KEY` and `SPACESHIP_API_SECRET` before running. Replace `example.com` with your domain and `"@"` with a subdomain label if needed.

API reference: https://docs.spaceship.dev/#tag/DNS-records

## Running

### Binary

```bash
go build -o bin/dynadnsaur ./cmd
export SPACESHIP_API_KEY=...
export SPACESHIP_API_SECRET=...
./bin/dynadnsaur -config examples/spaceship.yaml
```

### Docker

```bash
docker build -t dynadnsaur .

docker run -d \
  -e SPACESHIP_API_KEY=... \
  -e SPACESHIP_API_SECRET=... \
  -v /etc/dynadnsaur:/etc/dynadnsaur:ro \
  -v /var/lib/dynadnsaur:/var/lib/dynadnsaur \
  dynadnsaur
```

Mount a persistent volume for the state file directory so the last known IP
survives container restarts. Set `state_file: /var/lib/dynadnsaur/last_ip.txt`
in your config.

### systemd

Install the unit file and enable the service:

```bash
sudo cp contrib/dynadnsaur.service /etc/systemd/system/
sudo useradd -r -s /sbin/nologin dynadnsaur
sudo mkdir -p /etc/dynadnsaur /var/log/dynadnsaur /var/lib/dynadnsaur
sudo chown dynadnsaur: /var/log/dynadnsaur /var/lib/dynadnsaur

# Write secrets (never commit this file)
sudo install -m 600 -o dynadnsaur /dev/null /etc/dynadnsaur/env
echo "SPACESHIP_API_KEY=..." | sudo tee -a /etc/dynadnsaur/env
echo "SPACESHIP_API_SECRET=..." | sudo tee -a /etc/dynadnsaur/env

sudo cp examples/spaceship.yaml /etc/dynadnsaur/config.yaml
# Edit /etc/dynadnsaur/config.yaml: set state_file and log_file paths

sudo systemctl daemon-reload
sudo systemctl enable --now dynadnsaur
```

For log rotation, create `/etc/logrotate.d/dynadnsaur`:

```
/var/log/dynadnsaur.log {
    daily
    rotate 7
    compress
    missingok
    notifempty
    postrotate
        systemctl kill -s HUP dynadnsaur.service
    endscript
}
```

## Releasing

Releases are fully automated by the [release workflow](.github/workflows/release.yml). Cutting a release is just tagging a commit.

### Versioning

DynaDNSaur follows [Semantic Versioning](https://semver.org):

| Situation | Example |
|---|---|
| Bug fix or patch | `v1.0.1` |
| New backward-compatible feature | `v1.1.0` |
| Breaking change | `v2.0.0` |
| Pre-release / beta | `v1.1.0-beta.1` |

### Steps

1. Make sure all changes are merged into `main` and CI is green.
2. Tag the commit and push:
   ```bash
   git tag v1.2.3
   git push origin v1.2.3
   ```
3. The release pipeline automatically:
   - Runs the full test suite.
   - Compiles binaries for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, and `windows/amd64`.
   - Packages each binary into a `.tar.gz` (or `.zip` on Windows) alongside the README, LICENSE, and example configs.
   - Generates `checksums.txt` for all archives.
   - Creates a GitHub Release with a grouped changelog.
   - Builds and pushes a multi-arch Docker image to GHCR.

The published GitHub Release and Docker image will be available at:
- **Releases**: `https://github.com/jakealves/dynadnsaur/releases/tag/v1.2.3`
- **Docker**: `ghcr.io/jakealves/dynadnsaur:v1.2.3`

### Pre-releases

Tags containing a pre-release identifier (e.g. `v1.1.0-beta.1`) are published as GitHub pre-releases automatically and will not be tagged `latest` on Docker.

### Rolling back

If a bad release is published, delete the tag to prevent further use and yank the GitHub Release:

```bash
git tag -d v1.2.3
git push origin :refs/tags/v1.2.3
```

Then delete the release manually from the GitHub Releases page.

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

# Build Docker image
docker build -t dynadnsaur .
```

## Package Layout

```
cmd/                — application entrypoint and main loop
contrib/            — systemd unit file and other operational configs
examples/           — ready-to-use provider config examples
internal/config/    — config loading, validation, env var expansion
internal/ip/        — public IP detection
internal/logging/   — file logger setup
internal/state/     — last-known-IP persistence
internal/updater/   — request building and HTTP execution
```
