package ticker_test

import (
	"context"
	"fmt"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/ticker"
)

func Example() {
	ctx, cancel := context.WithCancel(context.Background())

	// первый тик приходит через interval; дальше — каждые interval.
	// Пример ждёт два тика и отменяет контекст, поэтому не зависит
	// от точного времени выполнения.
	ticks := make(chan struct{}, 2)

	done := ticker.Run(ctx, 5*time.Millisecond, func(ctx context.Context) {
		select {
		case ticks <- struct{}{}:
		default:
		}
	})

	<-ticks
	<-ticks
	cancel()
	<-done

	fmt.Println("получено тиков:", len(ticks))
	// Output: получено тиков: 0
}
