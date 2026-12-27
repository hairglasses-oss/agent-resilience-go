package resilience_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hairglasses-oss/agent-resilience-go/resilience"
)

func ExampleRetry() {
	breaker := resilience.NewCircuitBreaker("catalog", resilience.DefaultConfig())
	cfg := resilience.RetryConfig{
		MaxAttempts:  3,
		InitialDelay: time.Millisecond,
		RetryOn:      func(err error) bool { return errors.Is(err, context.DeadlineExceeded) },
	}
	calls := 0
	err := resilience.Retry(context.Background(), cfg, func() error {
		return breaker.Execute(func() error {
			calls++
			if calls < 3 {
				return context.DeadlineExceeded
			}
			return nil
		})
	})
	fmt.Println(calls, err, breaker.State())
	// Output: 3 <nil> closed
}

func ExampleCircuitBreaker_Execute() {
	breaker := resilience.NewCircuitBreaker("catalog", resilience.CircuitBreakerConfig{FailureThreshold: 1})
	_ = breaker.Execute(func() error { return errors.New("upstream failed") })
	err := breaker.Execute(func() error { return nil })
	fmt.Println(errors.Is(err, resilience.ErrCircuitOpen), breaker.State())
	// Output: true open
}
