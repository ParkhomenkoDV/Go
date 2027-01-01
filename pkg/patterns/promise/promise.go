// Package promise реализует промисы:
// функция запускается в горутине, а Then навешивает обработчики успеха и ошибки на её результат.
package promise

type result[T any] struct {
	value T
	err   error
}

// Promise[T] — отложенное вычисление с колбэками.
type Promise[T any] struct {
	result chan result[T]
}

// New запускает fn в горутине и возвращает Promise его результата.
//
// Канал результата ёмкостью один:
// если Then никто не навесил, горутина с fn всё равно завершится, а не останется висеть на отправке.
func New[T any](fn func() (T, error)) Promise[T] {
	promise := Promise[T]{
		result: make(chan result[T], 1),
	}

	go func() {
		defer close(promise.result)

		value, err := fn()
		promise.result <- result[T]{value: value, err: err}
	}()

	return promise
}

// Then в отдельной горутине дожидается результата и вызывает successFn при успехе или errorFn при ошибке.
//
// Вызов ничего не возвращает и не дожидается:
// если колбэк обязан завершиться раньше продолжения кода, синхронизируйтесь из него.
//
// nil-колбэк пропускается молча: передавать nil безопасно, паники в горутине не будет.
func (p *Promise[T]) Then(successFn func(T), errorFn func(error)) {
	go func() {
		result := <-p.result

		if result.err == nil {
			if successFn != nil {
				successFn(result.value)
			}

			return
		}

		if errorFn != nil {
			errorFn(result.err)
		}
	}()
}
