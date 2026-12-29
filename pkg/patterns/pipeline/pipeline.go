package pipeline

import "fmt"

func Generate[T any](values ...T) <-chan T {
	result := make(chan T)

	go func() {
		defer close(result)

		for _, value := range values {
			result <- value
		}
	}()

	return result
}

func Process[T any](in <-chan T, action func(T) T) <-chan T {
	result := make(chan T)

	go func() {
		defer close(result)

		for value := range in {
			result <- action(value)
		}
	}()

	return result
}

func main() {
	values := []int{1, 2, 3, 4, 5}
	mul := func(value int) int {
		return value * value
	}

	for value := range Process(Generate(values...), mul) {
		fmt.Println(value)
	}
}
