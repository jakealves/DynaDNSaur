# Contributing to DynaDNSaur

Thanks for your interest in contributing to DynaDNSaur! This document covers the basics for getting started.

## Development Setup

1. Install [Go](https://go.dev/dl/) (see `go.mod` for the required version).
2. Clone the repository:
   ```bash
   git clone https://github.com/jakealves/dynadnsaur.git
   cd dynadnsaur
   ```
3. Run the tests to make sure everything works:
   ```bash
   make test
   ```

## Making Changes

1. Fork the repository and create a feature branch from `main`.
2. Make your changes.
3. Run formatting, vetting, and tests:
   ```bash
   make fmt
   make vet
   make test
   ```
4. Commit your changes with a clear, descriptive message.
5. Open a pull request against `main`.

## Code Style

- Run `go fmt` on all Go files (CI enforces this).
- Run `go vet` to catch common mistakes.
- Write idiomatic Go: explicit error handling, small focused functions, wrapped errors with context.
- Add comments for exported types and functions. Skip comments on obvious code.

## Testing

- Add or update tests for any non-trivial changes.
- Prefer table-driven tests.
- Use `httptest` for HTTP behavior instead of making real network calls.
- Run the race detector: `go test -race ./...`

## Pull Request Guidelines

- Keep PRs focused. One logical change per PR.
- Update the README if your change affects user-facing behavior.
- Add or update example configs if you introduce new config fields.
- Make sure CI is green before requesting review.

## Reporting Bugs

Open a [bug report](https://github.com/jakealves/dynadnsaur/issues/new?template=bug_report.md) with:

- Your environment (OS, Go version, how you run DynaDNSaur).
- Steps to reproduce.
- Expected vs. actual behavior.
- Relevant log output (redact any secrets).

## Requesting Features

Open a [feature request](https://github.com/jakealves/dynadnsaur/issues/new?template=feature_request.md) describing:

- The use case or problem.
- Your proposed solution.
- Any alternatives you considered.

## Security Issues

Please report security vulnerabilities privately. See [SECURITY.md](SECURITY.md) for instructions.
