// Package timeout реализует ограничение времени на операцию.
//
// Долгие вызовы (запрос к базе, обращение к внешнему API) обязаны иметь дедлайн:
// иначе горутина висит вечно и съедает ресурсы.
// Пакет даёт стандартный способ «сделай это, но не дольше, чем N».
package timeout

import (
	"context"
	"errors"
	"time"
)

// ErrTimeout — операция не уложилась в отведённое время.
var ErrTimeout = errors.New("timeout: operation exceeded deadline")

// Do выполняет work с ограничением по времени d.
//
// Если work не завершился за d, возвращается ErrTimeout,
// а ctx, переданный в work, отменяется — так работа может сама прерваться.
// При успехе возвращается результат work и nil.
func Do[T any](d time.Duration, work func(ctx context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()

	type outcome struct {
		value T
		err   error
	}

	result := make(chan outcome, 1)

	go func() {
		value, err := work(ctx)
		result <- outcome{value: value, err: err}
	}()

	select {
	case o := <-result:
		return o.value, o.err
	case <-ctx.Done():
		var zero T

		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return zero, ErrTimeout
		}

		return zero, ctx.Err()
	}
}
