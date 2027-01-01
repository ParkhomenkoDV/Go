// Package transformer применяет функцию преобразования к каждому значению входящего канала.
package transformer

// Transformer возвращает канал, в который записываются результаты action от каждого значения входящего канала in.
//
// Вход вычитывается до закрытия, результат закрывается вместе с ним.
// Преобразование строго последовательное.
// Порядок значений сохраняется.
// Параллельного ускорения ступень не даёт (для него нужен worker_pool).
func Transformer[T any](in <-chan T, action func(T) T) <-chan T {
	result := make(chan T)

	go func() {
		defer close(result)

		for v := range in {
			result <- action(v)
		}
	}()

	return result
}
