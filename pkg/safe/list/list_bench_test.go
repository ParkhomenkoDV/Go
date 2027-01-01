package list

import (
	"slices"
	"testing"
)

// Пакетные переменные, чтобы компилятор не выкинул результаты вычислений.
var (
	sinkList   []int
	sinkMap    map[int]uint
	sinkSet    map[int]bool
	sinkLen    int
	sinkCap    int
	sinkValue  int
	sinkIndex  int
	sinkFound  bool
	sinkErr    error
	sinkLister Lister[int]
)

const (
	// benchListSize — размер списка для операций над одним элементом.
	benchListSize = 10
	// benchAppendSize — ёмкость заготовки в Benchmark_Append.
	benchAppendSize = 10
	// benchIntersectSize — размер списка-получателя в Benchmark_Intersect.
	benchIntersectSize = 100
	// benchSearchSize — размер списка для линейного поиска: Index, Count и Contains
	// проходят список целиком, поэтому прирост времени виден только на заметной длине.
	benchSearchSize = 1000
)

// benchItems — срез с элементами 0..n-1: заготовка создаётся один раз, setup в измеряемое
// время не входит.
func benchItems(n int) []int {
	items := make([]int, n)
	for i := range items {
		items[i] = i
	}
	return items
}

func Benchmark_New(b *testing.B) {
	items := benchItems(benchListSize)
	b.ReportAllocs()
	for b.Loop() {
		sinkLister = New(items, 0)
	}
	_ = sinkLister
}

func Benchmark_List(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkList = l.List()
	}
	_ = sinkList
}

func Benchmark_Map(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkMap = l.Map()
	}
	_ = sinkMap
}

func Benchmark_Set(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkSet = l.Set()
	}
	_ = sinkSet
}

func Benchmark_Len(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkLen = l.Len()
	}
	_ = sinkLen
}

func Benchmark_Cap(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkCap = l.Cap()
	}
	_ = sinkCap
}

func Benchmark_Get(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkValue, sinkErr = l.Get(benchListSize / 2)
	}
	_ = sinkValue
	_ = sinkErr
}

// Benchmark_GetOutOfRange — ветка ошибки: индекс за границами, новый массив не выделяется.
func Benchmark_GetOutOfRange(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkValue, sinkErr = l.Get(benchListSize)
	}
	_ = sinkValue
	_ = sinkErr
}

// Benchmark_Append — append в существующую ёмкость и append с выделением нового массива:
// стоимости двух веток различаются. Восстановление ёмкости выполняется на каждой итерации
// вне измеряемого отрезка, иначе ветка «grow» не делает аллокаций вовсе.
func Benchmark_Append(b *testing.B) {
	b.Run("withCapacity", func(b *testing.B) {
		l := New(make([]int, 0, benchAppendSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			l.Append(1)
			l.l = l.l[:len(l.l)-1] // длина возвращается, ёмкость остаётся
		}
		sinkList = l.List()
	})

	b.Run("grow", func(b *testing.B) {
		l := New(make([]int, 0, benchAppendSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			l.Append(1)
			l.l = make([]int, 0, benchAppendSize) // ёмкость возвращается к исходной
		}
		sinkList = l.List()
	})
}

// Benchmark_Insert — стоимость вставки отдельно от стоимости создания списка: заготовка и
// откат вставки делаются до и после измеряемого отрезка.
func Benchmark_Insert(b *testing.B) {
	b.Run("head", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			l.Insert(0, 9)
			l.l = l.l[1:] // сдвиг остаётся, длина возвращается
		}
		sinkList = l.List()
	})

	b.Run("middle", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			l.Insert(benchListSize/2, 9)
			l.l = slices.Delete(l.l, benchListSize/2, benchListSize/2+1)
		}
		sinkList = l.List()
	})

	b.Run("tail", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			l.Insert(benchListSize, 9)
			l.l = l.l[:len(l.l)-1]
		}
		sinkList = l.List()
	})
}

func Benchmark_Extend(b *testing.B) {
	receiver := benchItems(benchListSize)
	values := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		l := New(slices.Clone(receiver), 0)
		l.Extend(values)
		sinkList = l.List()
	}
}

func Benchmark_Remove(b *testing.B) {
	b.Run("head", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkErr = l.Remove(0)
			l.Append(0) // список возвращается в исходное состояние
		}
		sinkList = l.List()
	})

	b.Run("middle", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkErr = l.Remove(benchListSize / 2)
			l.Insert(benchListSize/2, benchListSize/2)
		}
		sinkList = l.List()
	})

	// Значения в списке нет: Remove проходит весь список и возвращает ValueNotFound.
	b.Run("notFound", func(b *testing.B) {
		l := New(benchItems(benchListSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkErr = l.Remove(-1)
		}
		sinkList = l.List()
	})
}

func Benchmark_Pop(b *testing.B) {
	l := New(benchItems(benchListSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkValue, sinkErr = l.Pop(benchListSize / 2)
	}
	_ = sinkValue
	_ = sinkErr
}

// Benchmark_Index — линейный поиск: отдельно до первого элемента, до последнего и до
// полного прохода списка при отсутствии значения.
func Benchmark_Index(b *testing.B) {
	b.Run("first", func(b *testing.B) {
		l := New(benchItems(benchSearchSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkIndex = l.Index(0)
		}
		_ = sinkIndex
	})

	b.Run("last", func(b *testing.B) {
		l := New(benchItems(benchSearchSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkIndex = l.Index(benchSearchSize - 1)
		}
		_ = sinkIndex
	})

	b.Run("notFound", func(b *testing.B) {
		l := New(benchItems(benchSearchSize), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkIndex = l.Index(-1)
		}
		_ = sinkIndex
	})
}

func Benchmark_Count(b *testing.B) {
	l := New(benchItems(benchSearchSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkLen = l.Count(benchSearchSize / 2)
	}
	_ = sinkLen
}

func Benchmark_Contains(b *testing.B) {
	l := New(benchItems(benchSearchSize), 0)
	b.ReportAllocs()
	for b.Loop() {
		sinkFound = l.Contains(benchSearchSize / 2)
	}
	_ = sinkFound
}

func Benchmark_Intersect(b *testing.B) {
	b.Run("oneList", func(b *testing.B) {
		l := New(benchItems(benchIntersectSize), 0)
		other := New(benchItems(benchIntersectSize/2), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkLister = l.Intersect(other)
		}
		_ = sinkLister
	})

	b.Run("twoLists", func(b *testing.B) {
		l := New(benchItems(benchIntersectSize), 0)
		other1 := New(benchItems(benchIntersectSize/2), 0)
		other2 := New(benchItems(benchIntersectSize/4), 0)
		b.ReportAllocs()
		for b.Loop() {
			sinkLister = l.Intersect(other1, other2)
		}
		_ = sinkLister
	})
}

// Benchmark_IsValidIndex — сравнение границ без чтения данных списка.
func Benchmark_IsValidIndex(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sinkFound = IsValidIndex(benchListSize, benchListSize)
	}
	_ = sinkFound
}
