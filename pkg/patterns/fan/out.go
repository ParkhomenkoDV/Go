package fan

// Out делит поток in на splits выходных каналов по round-robin:
// каждое значение уходит в следующий канал по очереди.
//
// Каналы закрываются, когда закрыт вход.
//
// ВНИМАНИЕ: выходы небуферизованные, а отправка неблокирующая (select с default).
// Если читатель очередного выхода ещё не встал на receive, значение молча отбрасывается.
// Паттерн годится для потоков, где потеря значения допустима.
// Для гарантированной доставки нужен читатель, готовый принять значение до отправки.
//
// При splits == 0 возвращает пустой срез и не читает in.
func Out[T any](in <-chan T, splits uint) []<-chan T {
	if splits == 0 {
		return nil
	}

	outs := make([]chan T, splits)
	for i := range outs {
		outs[i] = make(chan T)
	}

	go func() {
		idx := uint(0)
		for value := range in {
			select {
			case outs[idx] <- value:
			default:
			}

			idx = (idx + 1) % splits // if idx == splits { idx = 0 }
		}

		for _, ch := range outs {
			close(ch)
		}
	}()

	// can not cast []chan T to []<-chan T
	results := make([]<-chan T, splits)
	for i := range splits {
		results[i] = outs[i]
	}

	return results
}
