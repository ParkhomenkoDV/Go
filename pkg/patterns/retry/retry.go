// Package retry реализует повторные попытки операции с backoff.
//
// Сетевые и дисковые операции падают временно:
// один и тот же вызов имеет смысл повторить, надеясь, что следующая попытка пройдёт.
// Backoff (нарастающая пауза) не даёт добить упавший сервис частыми запросами и даёт ему время восстановиться.
//
// Отличие от простого цикла:
// количество попыток, пауза между ними и условие «повторять ли ошибку» настраиваются отдельно.
package retry

import (
	"context"
	"time"
)

// Config — настройки повторных попыток.
type Config struct {
	// Attempts — общее число попыток, включая первую. 0 означает 1.
	Attempts int
	// Base — первая пауза между попытками.
	Base time.Duration
	// Max — потолок паузы; растущая пауза не превышает его.
	Max time.Duration
	// Retryable решает, повторять ли ошибку. nil означает повторять всё.
	Retryable func(error) bool
}

// ErrAttempts — исчерпан лимит попыток; оборачивает ошибку последней попытки.
type ErrAttempts struct {
	Attempts int
	Err      error
}

func (e *ErrAttempts) Error() string {
	return "retry: attempts exhausted: " + e.Err.Error()
}

func (e *ErrAttempts) Unwrap() error { return e.Err }

// Do выполняет op, повторяя при ошибке согласно cfg.
//
// Пауза растёт геометрически: base, base*2, base*4, … но не выше max.
// Пауза прерывается при отмене ctx — тогда Do возвращает ошибку попытки, а не ErrAttempts.
//
// Возвращает результат успешной попытки или ошибку, из-за которой попытки закончились.
func Do(ctx context.Context, cfg Config, op func(ctx context.Context) error) error {
	attempts := max(cfg.Attempts, 1)

	var lastErr error

	for attempt := range attempts {
		if attempt > 0 {
			// Пауза должна уметь прерваться отменой, иначе
			// горутина стояла бы на time.Sleep до его конца.
			if err := sleep(ctx, pause(cfg, attempt)); err != nil {
				return lastErr
			}
		}

		if err := op(ctx); err != nil {
			lastErr = err

			if cfg.Retryable != nil && !cfg.Retryable(err) {
				return err
			}

			continue
		}

		return nil
	}

	return &ErrAttempts{Attempts: attempts, Err: lastErr}
}

// pause вычисляет паузу перед попыткой номер attempt (1-based):
// base, base*2, base*4, … но не выше cfg.Max.
func pause(cfg Config, attempt int) time.Duration {
	if cfg.Base <= 0 {
		return 0
	}

	p := cfg.Base

	for range attempt - 1 {
		p *= 2
	}

	if cfg.Max > 0 && p > cfg.Max {
		return cfg.Max
	}

	return p
}

// sleep ждёт d, прерываясь при отмене ctx.
func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
