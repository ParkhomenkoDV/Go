package tee_test

import (
	"fmt"
	"sync"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/tee"
)

func Example() {
	const (
		splits = 2
		total  = 5
	)

	channel := make(chan int)
	channels := tee.Tee(channel, splits)

	// Tee использует неблокирующую отправку (select с default):
	// значение теряется, если читатель нужного выхода не успел
	// встать на receive. Поэтому Readers запускаются и подтверждают
	// готовность, и только затем producer начинает писать.
	ready := make(chan struct{}, splits)

	counters := make([]int, splits)

	var wg sync.WaitGroup
	wg.Add(splits)
	for i := range splits {
		go func(idx int) {
			defer wg.Done()
			ready <- struct{}{}
			for range channels[idx] {
				counters[idx]++
			}
		}(i)
	}

	for range splits {
		<-ready
	}

	go func() {
		defer close(channel)
		for i := range total {
			channel <- i
			// Отправка Tee неблокирующая: пауза даёт каждому читателю
			// успеть забрать значение из всех выходов, иначе потери.
			time.Sleep(5 * time.Millisecond)
		}
	}()

	wg.Wait()

	fmt.Println("каждый читатель получил все значения:",
		counters[0] == total && counters[1] == total)
	// Output: каждый читатель получил все значения: true
}
