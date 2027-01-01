package promise_test

import (
	"fmt"
	"sync"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/promise"
)

func Example() {
	job := func() (string, error) {
		time.Sleep(1 * time.Second)
		return "ok", nil
	}

	var wg sync.WaitGroup
	wg.Add(1)

	promise := promise.New(job)
	promise.Then(
		func(value string) {
			defer wg.Done()
			fmt.Println("success", value)
		},
		func(err error) {
			defer wg.Done()
			fmt.Println("error", err.Error())
		},
	)

	wg.Wait()
	// Output: success ok
}
