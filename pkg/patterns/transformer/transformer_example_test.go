package transformer_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/transformer"
)

func Example() {
	channel := make(chan int)

	go func() {
		defer close(channel)

		for i := range 5 {
			channel <- i
		}
	}()

	mul := func(value int) int {
		return value * value
	}

	for number := range transformer.Transformer(channel, mul) {
		fmt.Println(number)
	}

	// Output:
	// 0
	// 1
	// 4
	// 9
	// 16
}
