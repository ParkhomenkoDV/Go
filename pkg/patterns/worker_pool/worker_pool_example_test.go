package worker_pool_test

import (
	"fmt"
	"sort"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/worker_pool"
)

func Example() {
	const (
		values  = 20
		workers = 4
	)

	in := make(chan int)

	go func() {
		defer close(in)

		for i := range values {
			in <- i
		}
	}()

	pool := worker_pool.New(in, workers, func(value int) int {
		return value * 2
	})

	results := make([]int, 0, values)
	for value := range pool.Results() {
		results = append(results, value)
	}

	// порядок не сохраняется — воркеры обрабатывают значения параллельно
	sort.Ints(results)
	fmt.Println("count:", len(results), "first:", results[0], "last:", results[len(results)-1])
	// Output: count: 20 first: 0 last: 38
}

func ExamplePool_Wait() {
	in := make(chan int)

	go func() {
		defer close(in)

		for i := range 5 {
			in <- i
		}
	}()

	pool := worker_pool.New(in, 2, func(value int) string {
		return "done"
	})

	// Wait дожидается обработки всех значений, поэтому результаты
	// обязательно читаются — иначе воркеры стояли бы на отправке.
	go func() {
		for range pool.Results() {
		}
	}()

	pool.Wait()

	fmt.Println("all processed")
	// Output: all processed
}
