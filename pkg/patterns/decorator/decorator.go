// Package decorator реализует добавление поведения к существующему коду без его изменения.
//
// Декоратор — это функция, которая принимает одну функцию и возвращает новую:
// с логированием, повтором попыток, метриками или трассировкой.
// Вызывающий код не знает, что работает обёртка.
//
// Отличие от middleware:
// middleware обычно работает со списком обработчиков и цепочкой, а декоратор оборачивает одну функцию в одну функцию.
package decorator

import (
	"log/slog"
	"time"
)

// Log оборачивает fn логированием начала и конца вызова.
//
// Длительность пишется в полях slog, поэтому лог остаётся структурированным.
func Log(logger *slog.Logger, name string, fn func()) func() {
	if logger == nil {
		logger = slog.Default()
	}

	return func() {
		logger.Info("call start", "decorator", name)

		start := time.Now()
		fn()

		logger.Info("call done", "decorator", name, "duration", time.Since(start))
	}
}

// Retry оборачивает fn повтором попыток при панике.
//
// Паника перехватывается и гасится:
// попытка считается неуспешной и повторяется.
// Это защита от единичного сбоя, а не замена обработки ошибок.
func Retry(fn func(), attempts int) func() {
	if attempts < 1 {
		attempts = 1
	}

	return func() {
		for range attempts {
			if callOnce(fn) {
				return
			}
		}
	}
}

// callOnce выполняет fn, перехватывая панику.
// Возвращает true, если fn отработал без паники.
func callOnce(fn func()) (ok bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			ok = false
		}
	}()

	fn()

	return true
}
