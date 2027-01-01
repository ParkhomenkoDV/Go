// Package context_cancel реализует отмену работы через context.Context.
//
// В отличие от пакета done, где отмена передаётся собственным каналом, здесь источником служит стандартный context:
// он умеет таймауты, дедлайны и вложенную отмену («отменили родителя — отменились дети»).
//
// Паттерн нужен, когда фоновая работа обязана остановиться вместе с вызывающим кодом: горутина слушает ctx.Done(), а не самодельный канал.
package contextcancel

import (
	"context"
)

// Do запускает work в горутине и сообщает о завершении через done-канал.
//
// Отмена приходит из ctx: при cancel, таймауте или отмене родителя горутина прерывается, и done закрывается.
// Возвращённый канал закрытия удобен, чтобы дождаться остановки горутины.
func Do(ctx context.Context, work func(ctx context.Context)) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		// ctx уже мог быть отменён к моменту вызова —
		// work при этом не запускается вовсе.
		if ctx.Err() != nil {
			return
		}

		work(ctx)
	}()

	return done
}

// Go запускает работу, которая обязана уважать отмену, и возвращает функцию ожидания её завершения.
//
// Возврат Wait нужен, когда work должен завершиться раньше продолжения кода (например, перед выходом из программы).
func Go(ctx context.Context, work func(ctx context.Context)) (done <-chan struct{}, wait func()) {
	done = Do(ctx, work)

	wait = func() {
		<-done
	}

	return done, wait
}
