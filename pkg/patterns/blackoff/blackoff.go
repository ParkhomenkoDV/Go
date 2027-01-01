// Package backoff реализует вычисление паузы с нарастанием.
//
// При повторных попытках постоянное короткое ожидание добивает упавший сервис.
// Backoff удваивает паузу с каждой попыткой и ограничивает её сверху — сервису даётся время восстановиться.
package backoff

import (
	"math"
	"time"
)

// Config — параметры нарастающей паузы.
type Config struct {
	// Base — первая пауза.
	Base time.Duration
	// Max — потолок паузы; 0 означает «без потолка».
	Max time.Duration
	// Factor — множитель роста; 0 или 1 означает удвоение.
	Factor float64
}

// Pause возвращает паузу перед попыткой номер attempt (1-based).
//
// При attempt <= 1 возвращается Base. Дальше пауза растёт
// геометрически: Base * Factor^(attempt-1), но не выше Max.
func Pause(cfg Config, attempt int) time.Duration {
	if attempt <= 1 {
		return cfg.Base
	}

	factor := cfg.Factor
	if factor <= 1 {
		factor = 2
	}

	pause := float64(cfg.Base) * math.Pow(factor, float64(attempt-1))

	if cfg.Max > 0 && pause > float64(cfg.Max) {
		return cfg.Max
	}

	if pause > float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64)
	}

	return time.Duration(pause)
}
