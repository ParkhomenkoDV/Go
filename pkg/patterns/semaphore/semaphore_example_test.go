package semaphore_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/semaphore"
)

func Example() {
	const workers = 12
	const limit = 5

	var wg sync.WaitGroup
	wg.Add(workers)

	semaphore := semaphore.New(limit)

	var inside atomic.Int64
	var maxInside atomic.Int64

	for range workers {
		semaphore.Acquire()

		go func() {
			defer func() {
				wg.Done()
				semaphore.Release()
			}()

			current := inside.Add(1)
			for {
				max := maxInside.Load()
				if current <= max || maxInside.CompareAndSwap(max, current) {
					break
				}
			}

			time.Sleep(10 * time.Millisecond)
			inside.Add(-1)
		}()
	}

	wg.Wait()

	fmt.Println("пик не превысил лимит:", maxInside.Load() <= limit)
	// Output: пик не превысил лимит: true
}
