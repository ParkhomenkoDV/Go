package take_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/take"
)

func Example() {
	// источник бесконечен: генератор может работать вечно
	source := make(chan int)

	go func() {
		defer close(source)

		for i := range 1000 {
			source <- i
		}
	}()

	// берём только первые три значения
	for value := range take.Take(source, 3) {
		fmt.Println(value)
	}
	// Output:
	// 0
	// 1
	// 2
}

func ExampleTake_zero() {
	source := make(chan int)
	close(source)

	// при n <= 0 результат пуст и закрыт
	for value := range take.Take(source, 0) {
		fmt.Println(value)
	}

	fmt.Println("пусто")
	// Output: пусто
}
