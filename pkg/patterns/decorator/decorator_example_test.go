package decorator_test

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/decorator"
)

func Example() {
	// логгер пишем в io.Discard, чтобы вывод примера не зависел
	// от времени выполнения и формата slog
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	original := func() {
		fmt.Println("основная работа")
	}

	// оборачиваем в логирование; вызывающий код не знает об обёртке
	logged := decorator.Log(logger, "task", original)

	logged()
	// Output: основная работа
}

func ExampleRetry() {
	attempts := 0

	flaky := func() {
		attempts++

		if attempts < 3 {
			panic("сбой")
		}
	}

	retried := decorator.Retry(flaky, 5)

	retried()

	fmt.Println("attempts:", attempts)
	// Output: attempts: 3
}
