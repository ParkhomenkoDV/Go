package tee

import (
	"fmt"
	"sync"
)

func Tee[T any](in <-chan T, splits int) []<-chan T {
	outs := make([]chan T, splits)
	for i := range splits {
		outs[i] = make(chan T)
	}

	go func() {
		for value := range in {
			for i := 0; i < splits; i++ {
				select {
				case outs[i] <- value:
				default:
				}
			}
		}

		for _, ch := range outs {
			close(ch)
		}
	}()

	// can not cast []chan T to []<-chan T
	results := make([]<-chan T, splits)
	for i := range splits {
		results[i] = outs[i]
	}

	return results
}

func main() {
	channel := make(chan int)

	go func() {
		defer close(channel)

		for i := range 5 {
			channel <- i
		}
	}()

	splits := 2

	var wg sync.WaitGroup
	wg.Add(splits)

	channels := Tee(channel, splits)

	go func() {
		defer wg.Done()

		for value := range channels[0] {
			fmt.Println("ch1: ", value)
		}
	}()

	go func() {
		defer wg.Done()

		for value := range channels[1] {
			fmt.Println("ch2: ", value)
		}
	}()

	wg.Wait()
}
