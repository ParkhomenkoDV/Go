package backoff_test

import (
	"fmt"
	"time"

	backoff "github.com/ParkhomenkoDV/Go/pkg/patterns/blackoff"
)

func Example() {
	cfg := backoff.Config{
		Base: 100 * time.Millisecond,
		Max:  time.Second,
	}

	for attempt := range 5 {
		fmt.Println(backoff.Pause(cfg, attempt+1))
	}
	// Output:
	// 100ms
	// 200ms
	// 400ms
	// 800ms
	// 1s
}

func ExamplePause_factor() {
	cfg := backoff.Config{
		Base:   10 * time.Millisecond,
		Factor: 3,
	}

	fmt.Println(backoff.Pause(cfg, 1), backoff.Pause(cfg, 3))
	// Output: 10ms 90ms
}
