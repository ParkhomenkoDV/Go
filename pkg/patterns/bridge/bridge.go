// Package bridge "мост" между каналом каналов и каналом значений:
// последовательно вычитывает содержимое всех входящих каналов.
package bridge

func Bridge[T any](in chan chan T) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)

		for ch := range in {
			for value := range ch { // каждый входящий канал читается до закрытия
				out <- value
			}
		}
	}()

	return out
}
