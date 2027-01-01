// Package repeat реализует повторение значения в канал.
//
// Нужен, когда одно значение (или событие) надо подать в поток несколько раз: рассылка уведомления, периодический пинг.
package repeat

import "time"

// Value возвращает канал, в который value записано ровно times раз.
//
// Канал закрывается после последней записи.
// При times <= 0 возвращается закрытый канал.
func Value[T any](value T, times int) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)

		for range times {
			out <- value
		}
	}()

	return out
}

// Every возвращает канал, который шлёт value каждые interval, пока не закрыт канал stop.
//
// Остановка — через закрытие stop; тогда канал закрывается.
// При interval == 0 значения шлются без задержки.
func Every[T any](value T, interval time.Duration, stop <-chan struct{}) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		if interval <= 0 {
			for {
				select {
				case <-stop:
					return
				default:
					out <- value
				}
			}
		}

		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				out <- value
			}
		}
	}()

	return out
}
