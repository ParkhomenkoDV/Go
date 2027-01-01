// Package filter пропускает через канал только те значения, которые удовлетворяют предикату.
package filter

// Filter возвращает канал, в который попадают только значения in, для которых filter вернул true.
// Канал in вычитывается до закрытия. Результат закрывается вместе с ним.
//
// Отбрасывание значения не прерывает поток: фильтр работает до тех пор, пока открыт вход.
// Предикат вызывается из горутины Filter последовательно, по одному значению за раз.
func Filter[T any](in <-chan T, filter func(T) bool) <-chan T {
	result := make(chan T)

	go func() {
		defer close(result)

		for value := range in {
			if filter(value) {
				result <- value
			}
		}
	}()

	return result
}
