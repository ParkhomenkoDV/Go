package dict

import "testing"

var (
	sinkMap    map[int]any
	sinkKeys   []int
	sinkValues []any
	sinkLen    int
	sinkValue  any
	sinkOK     bool
	sinkDicter Dicter[int]
)

// benchMap — карта-заготовка с ключами 0..n-1 и значениями того же вида.
// Создаётся один раз на бенчмарк, setup в измеряемое время не входит.
func benchMap(n int) map[int]any {
	m := make(map[int]any, n)
	for i := 0; i < n; i++ {
		m[i] = i
	}
	return m
}

func Benchmark_Map(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		sinkMap = dic.Map()
	}
	_ = sinkMap
}

func Benchmark_Keys(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		sinkKeys = dic.Keys()
	}
	_ = sinkKeys
}

func Benchmark_Values(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		sinkValues = dic.Values()
	}
	_ = sinkValues
}

func Benchmark_Len(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		sinkLen = dic.Len()
	}
	_ = sinkLen
}

func Benchmark_Get(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		sinkValue, sinkOK = dic.Get(5)
	}
	_, _ = sinkValue, sinkOK
}

func Benchmark_Set(b *testing.B) {
	dic := New(benchMap(10))
	b.ReportAllocs()
	for b.Loop() {
		dic.Set(5, "value") // путь «обновление существующего ключа»
	}
	sinkMap = dic.Map()
}

func Benchmark_Intersect(b *testing.B) {
	dic := New(benchMap(100))   // ключи 0..99
	other1 := New(benchMap(50)) // ключи 0..49
	other2 := New(benchMap(25)) // ключи 0..24
	b.ReportAllocs()
	for b.Loop() {
		sinkDicter = dic.Intersect(other1, other2)
	}
	_ = sinkDicter
}
