package barrier_test

import (
	"fmt"
	"sync"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/barrier"
)

func Example() {
	const (
		rounds  = 2
		workers = 3
	)

	b := barrier.New(workers)

	var wg sync.WaitGroup
	wg.Add(workers)

	var mu sync.Mutex
	done := make([]string, 0, workers)

	for range workers {
		go func() {
			defer wg.Done()

			for range rounds {
				// ждем, пока все воркеры дойдут до начала раунда
				b.Before()
				// ждем, пока все воркеры завершат раунд
				b.After()

				mu.Lock()
				done = append(done, "worker done")
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	fmt.Println(done[0]) // Output: worker done
}
