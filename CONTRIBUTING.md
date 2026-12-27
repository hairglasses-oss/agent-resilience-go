# Contributing to agent-resilience-go

Thank you for your interest. This is a small library with one maintainer, so
replies may take a few days.

## Development setup

Requirements: Go 1.25 or newer. The module has no third-party dependencies.

Run these checks before opening a pull request:

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build ./...
```

`gofmt -l .` must print nothing.

## Guidelines

1. Open an issue first for any change to the exported API.
2. Add or update a test with each behavior change. Prefer table-driven tests.
3. Keep the standard library as the only dependency.
4. Keep commits small and describe what changed and why.
5. Do not include secrets, internal host names or personal data in code, tests or fixtures.

By contributing you agree that your contribution is licensed under the
license in the LICENSE file.
