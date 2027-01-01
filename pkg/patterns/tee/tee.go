// Package tee разделяет один канал на несколько копий:
// каждое значение рассылается во все выходные каналы.
package tee

// Tee рассылает каждое значение in во все splits выходных каналов.
// Канал in вычитывается до закрытия; выходы закрываются вместе с ним.
//
// ВНИМАНИЕ: выходы небуферизованные, а отправка неблокирующая (select с default).
// Если читатель очередного выхода ещё не встал на receive, значение для него молча теряется.
// Выход получает значение только если его читатель успел встать на receive к моменту отправки.
//
// При splits <= 0 возвращает пустой срез и не читает in.
func Tee[T any](in <-chan T, splits int) []<-chan T {
	if splits <= 0 {
		return nil
	}

	outs := make([]chan T, splits)
	for i := range outs {
		outs[i] = make(chan T)
	}

	go func() {
		defer func() {
			for _, ch := range outs {
				close(ch)
			}
		}()

		for value := range in {
			for i := range outs {
				select {
				case outs[i] <- value:
				default:
				}
			}
		}
	}()

	// нельзя привести []chan T к []<-chan T
	results := make([]<-chan T, splits)
	for i := range results {
		results[i] = outs[i]
	}

	return results
}
