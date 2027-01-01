package bridge_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/bridge"
)

func Example() {
	channelChannels := make(chan chan string)

	go func() {
		channel1 := make(chan string, 3)
		for range 3 {
			channel1 <- "1"
		}
		close(channel1)

		channel2 := make(chan string, 3)
		for range 3 {
			channel2 <- "2"
		}
		close(channel2)

		channelChannels <- channel1
		channelChannels <- channel2
		close(channelChannels)
	}()

	for value := range bridge.Bridge(channelChannels) {
		fmt.Println(value)
	}

	// Output:
	// 1
	// 1
	// 1
	// 2
	// 2
	// 2
}
