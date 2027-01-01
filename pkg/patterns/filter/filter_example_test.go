package filter_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/filter"
)

func Example() {
	channel := make(chan int)

	go func() {
		defer close(channel)

		for i := range 10 {
			channel <- i
		}
	}()

	isOdd := func(value int) bool {
		return value%2 != 0
	}

	for value := range filter.Filter(channel, isOdd) {
		fmt.Println(value)
	}

	// Output:
	// 1
	// 3
	// 5
	// 7
	// 9
}
