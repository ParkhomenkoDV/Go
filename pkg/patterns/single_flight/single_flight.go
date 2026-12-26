package singleflight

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

type SingleFlight struct {
	calls map[string]*call
	mu    sync.Mutex
}

func NewSingleFlight() *SingleFlight {
	return &SingleFlight{
		calls: make(map[string]*call),
	}
}

func (sf *SingleFlight) Do(key string, action func() (any, error)) (any, error) {
	sf.mu.Lock()
	if call, found := sf.calls[key]; found {
		sf.mu.Unlock()
		return sf.wait(call)
	}

	call := &call{
		done: make(chan struct{}),
	}

	sf.calls[key] = call
	sf.mu.Unlock()

	go func() {
		defer func() {
			sf.mu.Lock()
			close(call.done)
			delete(sf.calls, key)
			sf.mu.Unlock()
		}()

		call.val, call.err = action()
	}()

	return sf.wait(call)
}

func (sf *SingleFlight) wait(call *call) (any, error) {
	<-call.done
	return call.val, call.err
}

func main() {
	const inFlight = 5
	var wg sync.WaitGroup
	wg.Add(inFlight)

	singleFlight := NewSingleFlight()

	const key = "popular"
	for i := 0; i < inFlight; i++ {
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
