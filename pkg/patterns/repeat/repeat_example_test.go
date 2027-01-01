package repeat_test

import (
	"fmt"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/repeat"
)

func Example() {
	// значение подаётся в поток три раза
	for value := range repeat.Value("ping", 3) {
		fmt.Println(value)
	}
	// Output:
	// ping
	// ping
	// ping
}

func ExampleEvery() {
	stop := make(chan struct{})

	// шлём значение каждые 10 мс, пока не закроем stop
	stream := repeat.Every("tick", 10*time.Millisecond, stop)

	received := 0

	for value := range stream {
		fmt.Println(value)
		received++

		if received == 3 {
			close(stop)
		}
	}

	fmt.Println("остановлено")
	// Output:
	// tick
	// tick
	// tick
	// остановлено
}
