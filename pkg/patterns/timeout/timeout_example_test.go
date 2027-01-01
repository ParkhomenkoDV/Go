package timeout_test

import (
	"context"
	"fmt"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/timeout"
)

func Example() {
	value, err := timeout.Do(100*time.Millisecond, func(ctx context.Context) (string, error) {
		// работа успевает внутри дедлайна
		return "готово", nil
	})

	fmt.Println(value, err)
	// Output: готово <nil>
}

func ExampleDo_timeout() {
	_, err := timeout.Do(10*time.Millisecond, func(ctx context.Context) (string, error) {
		// работа затягивается дольше дедлайна
		<-ctx.Done()

		return "", ctx.Err()
	})

	fmt.Println("ошибка:", err)
	// Output: ошибка: timeout: operation exceeded deadline
}
