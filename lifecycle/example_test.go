package lifecycle_test

import (
	"context"
	"fmt"

	"github.com/hairglasses-oss/agent-resilience-go/lifecycle"
)

func ExampleManager_Run() {
	m := lifecycle.New()
	m.OnShutdown(func(ctx context.Context) error {
		fmt.Println("close cache")
		return nil
	})
	m.OnShutdown(func(ctx context.Context) error {
		fmt.Println("close listener")
		return nil
	})
	err := m.Run(context.Background(), func(ctx context.Context) error { return nil })
	fmt.Println(err, m.Status())
	// Output:
	// close listener
	// close cache
	// <nil> stopped
}
