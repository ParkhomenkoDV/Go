// Package fan реализует разветвление (fan-in и fan-out)
// потоков значений через каналы.
package fan

import (
	"sync"
)

// In объединяет значения нескольких входных каналов в один выходной:
// читает все каналы одновременно и закрывает результат,
// когда закрыты все входы.
func In[T any](channels ...<-chan T) <-chan T {
	var wg sync.WaitGroup // ждём
	wg.Add(len(channels))

	result := make(chan T)
	for _, channel := range channels {
		go func() {
			defer wg.Done()

			for value := range channel {
				result <- value
			}
		}()
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	return result
}
