# agent-resilience-go

[![CI](https://github.com/hairglasses-oss/agent-resilience-go/actions/workflows/ci.yml/badge.svg)](https://github.com/hairglasses-oss/agent-resilience-go/actions/workflows/ci.yml)

Two Go 1.25 packages for long-running services. Both use only the standard library.

- `github.com/hairglasses-oss/agent-resilience-go/resilience` provides a circuit breaker, a registry of named breakers and cancellable retries.
- `github.com/hairglasses-oss/agent-resilience-go/lifecycle` runs a service with signal handling and reverse-order shutdown hooks.

## Install

```sh
go get github.com/hairglasses-oss/agent-resilience-go
```

## Protect an idempotent operation

```go
package service

import (
    "context"
    "errors"

    "github.com/hairglasses-oss/agent-resilience-go/resilience"
)

var breaker = resilience.NewCircuitBreaker("catalog", resilience.DefaultConfig())

func Refresh(ctx context.Context, read func(context.Context) error) error {
    cfg := resilience.DefaultRetryConfig(func(err error) bool {
        return errors.Is(err, context.DeadlineExceeded)
    })
    return resilience.Retry(ctx, cfg, func() error {
        return breaker.Execute(func() error { return read(ctx) })
    })
}
```

Share a breaker across calls to one dependency. The default opens after five consecutive failures. After one minute it accepts one probe at a time and closes after two successful probes. A panic counts as a failure and propagates. Late results from an earlier state cannot change the current state. Test for a rejected call with `errors.Is(err, resilience.ErrCircuitOpen)`.

Retries check cancellation before each attempt. The callback must honor its own context while running. The delay cap also applies to the first wait.

## Drain a service

Create a manager with `lifecycle.New()`, register hooks with `OnShutdown`, then call `Run(ctx, serve)`. A return from `serve`, cancellation, SIGINT or SIGTERM starts draining. Hooks run synchronously and share a 30-second deadline by default. Each hook must honor its context. Use a hook to wait for any required goroutines to stop.

## Status and limits

- Every non-nil error returned by the wrapped function counts as a failure. There is no error classification inside the breaker; use `RetryConfig.RetryOn` to decide what to retry.
- The breaker has no sliding window, failure-rate threshold, metrics or event callbacks. It counts failures in a row.
- Retry uses exponential backoff with no jitter and has no per-attempt timeout.
- `Run` does not wait for the `serve` function to return after a signal or cancellation. A hook that ignores its context can block `Run` past the drain deadline.
- Shutdown hooks run one at a time, never in parallel. `Status` returns a plain string and there is no health endpoint.
- The registry can create and configure breakers but cannot list or remove them.
- Tested on Linux only. The API is not frozen.

## Verify

On Linux with Go 1.25 or later and a C compiler for the race detector, run `go vet ./...` and `go test -race ./...`. The signal test sends SIGUSR1 only to its own test process.

## How it was built

The owner designed the packages and directed AI coding agents to write most of the code. The CI checks (gofmt, `go vet`, race-enabled tests and `govulncheck`) gate every change.

## Attribution

The resilience package adapts unpublished code by the same author (2025). The lifecycle implementation and tests come from other unpublished code by the same author (2024-2026). Both MIT notices are retained in [LICENSE](LICENSE).

## License

MIT. See [LICENSE](LICENSE).
