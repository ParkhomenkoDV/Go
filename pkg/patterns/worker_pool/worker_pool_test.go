package worker_pool_test

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/worker_pool"
)

// values генерирует входной канал с числами [0, n) и закрывает его.
func values(n int) chan int {
	in := make(chan int)

	go func() {
		defer close(in)

		for i := range n {
			in <- i
		}
	}()

	return in
}

func TestNewWorkerPool_ProcessesEveryValueOnce(t *testing.T) {
	const (
		total   = 500
		workers = 8
	)

	pool := worker_pool.New(values(total), workers, func(value int) int {
		return value * 3
	})

	got := make([]int, 0, total)
	for result := range pool.Results() {
		got = append(got, result)
	}

	slices.Sort(got)

	want := make([]int, 0, total)
	for i := range total {
		want = append(want, i*3)
	}

	if !slices.Equal(got, want) {
		t.Fatalf("результаты не совпали: получено %d значений, ожидалось %d", len(got), len(want))
	}
}

func TestNewWorkerPool_ZeroSizeStillProcesses(t *testing.T) {
	const total = 50

	pool := worker_pool.New(values(total), 0, func(value int) int {
		return value
	})

	got := 0
	for range pool.Results() {
		got++
	}

	if got != total {
		t.Fatalf("обработано %d значений, ожидалось %d", got, total)
	}
}

func TestNewWorkerPool_HandleCalledOncePerValue(t *testing.T) {
	const total = 200

	var calls atomic.Int64

	pool := worker_pool.New(values(total), 4, func(value int) int {
		calls.Add(1)

		return value
	})

	for range pool.Results() {
	}

	if calls.Load() != total {
		t.Fatalf("handle вызван %d раз, ожидалось %d", calls.Load(), total)
	}
}

// Wait дожидается обработки всех значений; результаты при этом читаются.
// Повторные вызовы из разных горутин безопасны.
func TestPool_Wait(t *testing.T) {
	const total = 100

	pool := worker_pool.New(values(total), 4, func(value int) int {
		return value
	})

	var (
		wg    sync.WaitGroup
		read  atomic.Int64
		ready = make(chan struct{})
	)

	wg.Add(3)

	go func() {
		defer wg.Done()

		close(ready)

		for range pool.Results() {
			read.Add(1)
		}
	}()

	for range 2 {
		go func() {
			defer wg.Done()

			<-ready

			pool.Wait()
		}()
	}

	wg.Wait()

	if read.Load() != total {
		t.Fatalf("прочитано %d результатов, ожидалось %d", read.Load(), total)
	}

	select {
	case _, opened := <-pool.Results():
		if opened {
			t.Fatal("Wait завершился до обработки всех значений")
		}
	default:
		t.Fatal("выходной канал не закрыт после Wait")
	}
}

// На пустом входе пул завершается сразу: обрабатывать нечего.
func TestPool_WaitOnEmptyInput(t *testing.T) {
	pool := worker_pool.New(values(0), 4, func(value int) int {
		return value
	})

	pool.Wait()

	if _, opened := <-pool.Results(); opened {
		t.Fatal("выходной канал пуст, но не закрыт")
	}
}
