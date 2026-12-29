package safe

import "testing"

var ()

// Пакетные переменные, чтобы компилятор не выкинул результаты вычислений.
var (
	benchDivisor  = 7
	benchZero     = 0
	benchDivisors = [8]int{1, 2, 3, 4, 5, 6, 7, 0}

	sinkInt     int
	sinkInt64   int64
	sinkFloat64 float64
	sinkErr     error
)

// BenchmarkDiv сравнивает нативное деление с безопасным Div.
func BenchmarkDiv(b *testing.B) {
	b.Run("native/int", func(b *testing.B) {
		d := benchDivisor
		for i := 0; i < b.N; i++ {
			sinkInt = (i + 1) / d
		}
	})

	b.Run("safe/int", func(b *testing.B) {
		d := benchDivisor
		for i := 0; i < b.N; i++ {
			sinkInt, sinkErr = Div(i+1, d)
		}
	})

	b.Run("safe-with-zero-branch/int", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkInt, sinkErr = Div(i+1, benchDivisors[i%len(benchDivisors)])
		}
	})

	b.Run("native/int64", func(b *testing.B) {
		d := int64(benchDivisor)
		for i := 0; i < b.N; i++ {
			sinkInt64 = int64(i+1) / d
		}
	})

	b.Run("safe/int64", func(b *testing.B) {
		d := int64(benchDivisor)
		for i := 0; i < b.N; i++ {
			sinkInt64, sinkErr = Div(int64(i+1), d)
		}
	})

	b.Run("native/float64", func(b *testing.B) {
		d := float64(benchDivisor)
		for i := 0; i < b.N; i++ {
			sinkFloat64 = float64(i+1) / d
		}
	})

	b.Run("safe/float64", func(b *testing.B) {
		d := float64(benchDivisor)
		for i := 0; i < b.N; i++ {
			sinkFloat64, sinkErr = Div(float64(i+1), d)
		}
	})
}

// BenchmarkDivZero — стоимость ветки ошибки при нулевом знаменателе.
// Нативное деление на ноль не бенчмаркится: оно паникует.
func BenchmarkDivZero(b *testing.B) {
	i := 0
	for b.Loop() {
		i++
		sinkInt, sinkErr = Div(i, benchZero)
	}
}
