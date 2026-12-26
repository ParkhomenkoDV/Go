package main

import "fmt"

func Range1(start, end int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for number := start; number < end; number++ {
			out <- number
		}
	}()

	return out
}

type Generator func() int

func Range2(start int) Generator {
	current := start
	return func() int {
		result := current
		current++
		return result
	}
}

func main() {
	g := Range2(10)
	for i := 0; i < 10; i++ {
		fmt.Println(g())
	}

	for number := range Range1(20, 30) {
		fmt.Println(number)
	}
}
