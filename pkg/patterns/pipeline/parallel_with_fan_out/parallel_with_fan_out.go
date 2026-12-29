package pipeline

import (
	"fmt"
	"sync"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/fan"
)

func parse(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)

		for data := range in {
			out <- fmt.Sprintf("parsed - %s", data)
		}
	}()

	return out
}

func send(in <-chan string, workers int) <-chan string {
	var wg sync.WaitGroup
	wg.Add(workers)

	splitted := fan.Out(in, uint(workers))
	out := make(chan string)

	for i := range workers {
		go func(idx int) {
			defer wg.Done()

			for data := range splitted[idx] {
				out <- fmt.Sprintf("sent - %s", data)
			}
		}(i)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	channel := make(chan string)

	go func() {
		defer close(channel)

		for range 5 {
			channel <- "value"
		}
	}()

	for value := range send(parse(channel), 2) {
		fmt.Println(value)
	}
}
