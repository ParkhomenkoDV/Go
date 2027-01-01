package batch_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/batch"
)

func Example() {
	in := make(chan int)

	go func() {
		defer close(in)

		for i := range 7 {
			in <- i
		}
	}()

	// группируем по 3: последний срез короче — остаток 7 % 3 == 1
	for group := range batch.Batch(in, 3) {
		fmt.Println(group)
	}
	// Output:
	// [0 1 2]
	// [3 4 5]
	// [6]
}
