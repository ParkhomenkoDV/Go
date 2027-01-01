package fan_test

import (
	"fmt"
	"sort"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/fan"
)

func ExampleIn() {
	channel1 := make(chan int)
	channel2 := make(chan int)
	channel3 := make(chan int)

	go func() {
		defer func() {
			close(channel1)
			close(channel2)
			close(channel3)
		}()

		for i := 0; i < 100; i += 3 {
			channel1 <- i
			channel2 <- i + 1
			channel3 <- i + 2
		}
	}()

	values := make([]int, 0, 102)
	for value := range fan.In(channel1, channel2, channel3) {
		values = append(values, value)
	}
	sort.Ints(values)

	fmt.Println("получено значений:", len(values), "первое:", values[0], "последнее:", values[len(values)-1])
	// Output: получено значений: 102 первое: 0 последнее: 101
}
