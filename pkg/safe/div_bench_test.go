package safe

import "testing"

// BenchmarkDiv сравнивает нативное деление с безопасным Div.
func BenchmarkDiv(b *testing.B) {
	var divisor = 7

	// Делитель не меняется — компилятор может вынести проверку d == 0 за цикл.
	b.Run("native/int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = (i + 1) / divisor
		}
	})

	b.Run("safe/int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = Div(i+1, divisor)
		}
	})

	// Ручная проверка без возврата ошибки — показывает «пол» стоимости
	// только от одной ветки `if`.
	b.Run("manual-check/int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if divisor == 0 {
				_ = 0
			} else {
				_ = (i + 1) / divisor
			}
		}
	})

	// Делитель меняется каждую итерацию — проверка на ноль не может
	// быть вынесена за пределы цикла (честная цена вызова Div).
	b.Run("safe-var-divisor/int", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = Div(i+1, i%7+1)
		}
	})

	b.Run("native/int64", func(b *testing.B) {
		d := int64(divisor)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = int64(i+1) / d
		}
	})

	b.Run("safe/int64", func(b *testing.B) {
		d := int64(divisor)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = Div(int64(i+1), d)
		}
	})

	b.Run("native/float64", func(b *testing.B) {
		d := float64(divisor)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = float64(i+1) / d
		}
	})

	b.Run("safe/float64", func(b *testing.B) {
		d := float64(divisor)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = Div(float64(i+1), d)
		}
	})
}

// BenchmarkDivZero — стоимость ветки ошибки при нулевом знаменателе.
// Нативное деление на ноль не бенчмаркится: оно паникует.
func BenchmarkDivZero(b *testing.B) {
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		_, _ = Div(i+1, 0)
	}
}
