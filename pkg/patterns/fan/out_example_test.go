package fan_test

import (
	"fmt"
	"sync"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/fan"
)

func ExampleOut() {
	input := make(chan int)
	channels := fan.Out(input, 2)

	// Выходные каналы Out небуферизованные, а отправка в Out — неблокирующая (select с default):
	// значение дойдёт, только если читатель нужного выхода уже ждёт на receive, иначе оно молча отбрасывается.
	// Поэтому Readers запускаются и получают время на подписку до первой отправки.

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		received int
	)

	for i := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range channels[i] {
				mu.Lock()
				received++
				mu.Unlock()
			}
		}()
	}

	time.Sleep(50 * time.Millisecond) // Readers подписались

	for i := range 10 {
		input <- i
	}
	close(input)

	wg.Wait()

	fmt.Println("получено:", received)
	// Выходы Out дропают значения при занятых читателях,
	// точное число полученных не гарантировано.
}
