// Package batch реализует группировку потока значений в срезы.
//
// Потоковую обработку удобно выполнять пачками:
// меньше накладных расходов на элемент, проще батчить запросы к базе.
// Batch собирает значения из канала в срезы фиксированного размера.
//
// Последний срез может быть короче size — это происходит, когда вход закончился не кратно size.
package batch

// Batch группирует значения in в срезы размера size.
//
// Канал закрывается, когда закрыт вход.
// Если size <= 0, возвращается пустой канал (группировать не по чему).
func Batch[T any](in <-chan T, size int) <-chan []T {
	out := make(chan []T)

	go func() {
		defer close(out)

		if size <= 0 {
			return
		}

		group := make([]T, 0, size)

		for value := range in {
			group = append(group, value)

			if len(group) == size {
				out <- group
				group = make([]T, 0, size)
			}
		}

		// Недогруженный остаток тоже отдаём: терять значения нельзя.
		if len(group) > 0 {
			out <- group
		}
	}()

	return out
}
