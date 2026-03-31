## Project Overview

DynaDNSaur is an open source, provider-agnostic dynamic DNS updater written in Go.

Its job is to:

1. Detect the machine's current public IP address.
2. Compare it to the last known IP.
3. If the IP changed, send a configurable HTTP request to update a DNS record.
4. Run well as either:
   - a standalone Go binary
   - a long-running service
   - a Docker container

The project should stay generic and not be tightly coupled to one DNS provider.

## Core Product Goals

- Keep the binary lightweight and easy to deploy.
- Support many DNS providers through configuration profiles rather than hardcoded provider logic.
- Make request construction highly configurable:
  - HTTP method
  - URL
  - headers
  - query params
  - body template
  - auth via headers or environment variables
- Be safe for unattended operation.
- Log clearly to a local file.
- Avoid unnecessary DNS update calls when the IP has not changed.

## Architecture Principles

- Prefer small packages with clear responsibilities.
- Keep provider-specific behavior in config or profile definitions whenever possible.
- Avoid overengineering early. Start with a simple, extensible design.
- Minimize external dependencies unless they clearly improve maintainability.
- Favor standard library packages when practical.

## Expected Package Responsibilities

Typical package layout should look something like:

- `cmd/`
  - application entrypoint
- `internal/config/`
  - config loading, validation, profile selection
- `internal/ip/`
  - public IP detection
- `internal/updater/`
  - request building and HTTP execution
- `internal/state/`
  - persistence of last known IP if needed
- `internal/logging/`
  - file logger setup and rotation helpers
- `internal/provider/`
  - optional profile helpers or provider abstractions

This does not need to be forced exactly if a simpler structure is better.

## Configuration Expectations

The application should support configuration for:

- check interval
- IP detection source(s)
- log file path
- DNS provider profile
- request method
- request URL
- request headers
- request query parameters
- request body template
- success status code handling
- timeout/retry behavior
- environment variable substitution for secrets

Prefer explicit config validation and clear startup errors.

## Provider Profile Philosophy

Provider support should be driven primarily by config profiles.

A profile may define:

- a base URL
- HTTP method
- required headers
- request body template
- success criteria
- provider-specific field mappings

Do not hardcode provider logic unless absolutely necessary.
If provider-specific code is introduced, keep it isolated and well documented.

## Logging

Logging should go to a local file.

Logging should include:

- startup and shutdown events
- config/profile selection
- detected public IP
- whether IP changed or stayed the same
- outbound update attempt
- success or failure details
- retry/backoff decisions

Do not log secrets, tokens, or full authorization headers.

## Security Rules

- Never print secrets to logs.
- Treat API tokens, credentials, and auth headers as sensitive.
- Prefer environment variables for secrets.
- Avoid writing sensitive request bodies to logs unless explicitly redacted.
- Be careful with example configs so they do not encourage insecure defaults.

## Reliability Rules

- DNS updates should be skipped if the current IP matches the last known IP.
- Network failures should be retried conservatively.
- The app should fail clearly on invalid config.
- The app should handle transient IP lookup failures gracefully.
- HTTP timeouts should always be set explicitly.
- Docker and service execution should be first-class use cases.

## Code Style

- Use idiomatic Go.
- Keep functions focused and small.
- Prefer explicit error handling.
- Return wrapped errors with context.
- Avoid unnecessary interfaces unless they improve testing or decoupling.
- Add comments for exported types/functions and non-obvious logic.
- Do not add excessive comments to obvious code.

## Testing Expectations

When making changes:

- add or update unit tests where practical
- prefer table-driven tests
- cover config parsing, templating, IP change detection, and request construction
- avoid tests that depend on live third-party services
- use `httptest` for HTTP behavior

Important areas to test:

- config parsing and validation
- template rendering
- header/query/body substitution
- unchanged IP behavior
- changed IP update flow
- HTTP error handling
- status code handling
- retry behavior if implemented

## Preferred Commands

Adjust these if the repo changes.

### Run tests

```bash
go test ./...
```

Format code

```bash
go fmt ./...
```

Vet code

```bash
go vet ./...
```

Run locally

```bash
go run ./cmd
```

Build binary

```bash
go build -o bin/dynadnsaur ./cmd
```

Build Docker image

```bash
docker build -t dynadnsaur .
```

Contribution Guidance

When making changes: 1. Understand whether the change belongs in generic config-driven behavior or true provider-specific logic. 2. Preserve backward compatibility where reasonable. 3. Keep the project simple to operate for self-hosters. 4. Update README and example config when behavior changes. 5. Add tests for non-trivial logic.

Things to Avoid
• Do not hardcode one provider as the default mental model.
• Do not assume all APIs use the same request shape.
• Do not log secrets.
• Do not introduce heavy frameworks.
• Do not silently swallow update failures.
• Do not make network calls in tests unless explicitly intended.

Current Naming

Project name: DynaDNSaur

Use this spelling consistently in:
• README
• package docs
• Docker image examples
• service examples
• release artifacts

When Unsure

Prefer:
• simpler design
• config-driven flexibility
• safe logging
• clear errors
• maintainable Go code
