package semaphore

import (
	"fmt"
	"sync"
	"time"
)

type Semaphore struct {
	tickets chan struct{}
}

func New(nTickets uint) Semaphore {
	return Semaphore{
		tickets: make(chan struct{}, nTickets),
	}
}

func (s *Semaphore) Acquare() {
	s.tickets <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.tickets
}

func main() {
	wg := sync.WaitGroup{}
	wg.Add(6)

	semaphore := New(5)
	for range 6 {
		semaphore.Acquare()

		go func() {
			defer func() {
				wg.Done()
				semaphore.Release()
			}()

			fmt.Println("working")
			time.Sleep(2 * time.Second)
			fmt.Println("Existing")
		}()
	}

	wg.Wait()
}
