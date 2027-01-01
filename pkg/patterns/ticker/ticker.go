// Package ticker реализует периодический запуск работы по расписанию.
//
// Нужен для фоновых задач: очистка кэша, отправка метрик, опрос внешнего сервиса.
// В отличие от time.Ticker пакет берёт на себя запуск горутины и корректную остановку.
package ticker

import (
	"context"
	"time"
)

// Run запускает work каждые interval, пока не закрыт ctx.
//
// Возвращает канал, который закрывается после остановки горутины:
// по нему можно дождаться завершения работы.
//
// Пауза между запусками фиксированная;
// пропущенные тики не копятся — если work длится дольше interval, следующий запуск идёт сразу.
func Run(ctx context.Context, interval time.Duration, work func(ctx context.Context)) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		if interval <= 0 {
			return
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				work(ctx)
			}
		}
	}()

	return done
}
