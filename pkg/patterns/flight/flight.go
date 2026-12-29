package flight

import (
	"fmt"
	"sync"
	"time"
)

type call struct {
	err error
	val any

	done chan struct{}
}

type Single struct {
	calls map[string]*call
	mu    sync.Mutex
}

func New() *Single {
	return &Single{
		calls: make(map[string]*call),
	}
}

func (s *Single) Do(key string, action func() (any, error)) (any, error) {
	s.mu.Lock()
	if call, found := s.calls[key]; found {
		s.mu.Unlock()
		return s.wait(call)
	}

	call := &call{
		done: make(chan struct{}),
	}

	s.calls[key] = call
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			close(call.done)
			delete(s.calls, key)
			s.mu.Unlock()
		}()

		call.val, call.err = action()
	}()

	return s.wait(call)
}

func (s *Single) wait(call *call) (any, error) {
	<-call.done
	return call.val, call.err
}

func main() {
	const inFlight = 5
	var wg sync.WaitGroup
	wg.Add(inFlight)

	singleFlight := New()

	const key = "popular"
	for i := range inFlight {
		go func() {
			defer wg.Done()

			value, err := singleFlight.Do(key, func() (any, error) {
				fmt.Println("single flight")
				time.Sleep(5 * time.Second)
				return "result", nil
			})

			fmt.Println(i, "=", value, err)
		}()
	}

	wg.Wait()
}
