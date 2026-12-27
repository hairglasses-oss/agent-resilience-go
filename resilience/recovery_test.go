package resilience

import (
	"context"
	"errors"
	"math"
	"testing"
	"testing/synctest"
	"time"
)

func TestSequentialProbesReleaseCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := DefaultConfig()
		cb := NewCircuitBreaker("service", cfg)
		for range cfg.FailureThreshold {
			if err := cb.Execute(func() error { return errBoom }); err != errBoom {
				t.Fatal(err)
			}
		}
		time.Sleep(cfg.Timeout)
		for range cfg.SuccessThreshold {
			if err := cb.Execute(func() error { return nil }); err != nil {
				t.Fatal(err)
			}
		}
		if state := cb.State(); state != StateClosed {
			t.Fatalf("state = %s", state)
		}
	})
}

func TestStaleSuccessDoesNotCountAsProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cb := NewCircuitBreaker("service", CircuitBreakerConfig{FailureThreshold: 1, SuccessThreshold: 1})
		started := make(chan struct{})
		release := make(chan struct{})
		done := make(chan error)
		go func() {
			done <- cb.Execute(func() error {
				close(started)
				<-release
				return nil
			})
		}()
		<-started
		cb.Execute(func() error { return errBoom })
		time.Sleep(time.Minute)
		before := cb.State()
		close(release)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if after := cb.State(); before != StateHalfOpen || after != StateHalfOpen {
			t.Fatalf("stale result changed recovery state from %s to %s", before, after)
		}
	})
}

func TestProbePanicReopensCircuit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cb := NewCircuitBreaker("service", CircuitBreakerConfig{FailureThreshold: 1})
		cb.Execute(func() error { return errBoom })
		time.Sleep(time.Minute)
		func() {
			defer func() {
				if recover() != errBoom {
					t.Fatal("panic did not propagate")
				}
			}()
			cb.Execute(func() error { panic(errBoom) })
		}()
		if state := cb.State(); state != StateOpen {
			t.Fatalf("state = %s", state)
		}
	})
}

func TestRetryAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Retry(ctx, DefaultRetryConfig(nil), func() error {
		t.Error("called after cancellation")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRetryCapsEveryDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := RetryConfig{MaxAttempts: 3, InitialDelay: time.Hour, MaxDelay: time.Second, Multiplier: math.MaxFloat64}
		start := time.Now()
		calls := 0
		err := Retry(context.Background(), cfg, func() error {
			if elapsed := time.Since(start); elapsed != time.Duration(calls)*time.Second {
				t.Errorf("retry %d started at %v", calls, elapsed)
			}
			calls++
			return errBoom
		})
		if calls != 3 || err != errBoom {
			t.Fatalf("%d calls, err = %v", calls, err)
		}
	})
}
