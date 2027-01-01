package retry_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/retry"
)

func Example() {
	attempts := 0

	err := retry.Do(context.Background(), retry.Config{
		Attempts: 5,
		Base:     0, // пауза не нужна: пример детерминированный
	}, func(ctx context.Context) error {
		attempts++

		if attempts < 3 {
			return errors.New("временный сбой")
		}

		return nil
	})

	fmt.Println("attempts:", attempts, "err:", err)
	// Output: attempts: 3 err: <nil>
}

func ExampleDo_exhausted() {
	err := retry.Do(context.Background(), retry.Config{
		Attempts: 3,
		Base:     0,
	}, func(ctx context.Context) error {
		return errors.New("постоянная ошибка")
	})

	var attemptsErr *retry.ErrAttempts

	fmt.Println("is ErrAttempts:", errors.As(err, &attemptsErr))
	// Output: is ErrAttempts: true
}

func ExampleDo_retryable() {
	permanent := errors.New("не повторять")

	calls := 0

	err := retry.Do(context.Background(), retry.Config{
		Attempts: 5,
		Base:     0,
		Retryable: func(err error) bool {
			return errors.Is(err, permanent)
		},
	}, func(ctx context.Context) error {
		calls++

		return permanent
	})

	fmt.Println("calls:", calls, "err:", err)
	// Output: calls: 1 err: не повторять
}
