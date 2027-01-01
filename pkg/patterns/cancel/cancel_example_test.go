package contextcancel_test

import (
	"context"
	"fmt"
	"time"

	contextcancel "github.com/ParkhomenkoDV/Go/pkg/patterns/cancel"
)

func Example() {
	ctx, cancel := context.WithCancel(context.Background())

	started := make(chan struct{})

	done, wait := contextcancel.Go(ctx, func(ctx context.Context) {
		close(started)

		// ждём отмену; при отмене ctx горутина выходит
		<-ctx.Done()
	})

	<-started
	cancel()
	wait()

	<-done // горутина завершилась
	fmt.Println("stopped")
	// Output: stopped
}

func ExampleDo() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	done := contextcancel.Do(ctx, func(ctx context.Context) {
		// работа прерывается по таймауту
		<-ctx.Done()
	})

	<-done

	fmt.Println("cancelled by timeout")
	// Output: cancelled by timeout
}
