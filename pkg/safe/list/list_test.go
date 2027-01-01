package list

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("nilSlice", func(t *testing.T) {
		l := New[int](nil, 0)

		assert.Empty(t, l.List())
		assert.Zero(t, l.Len())
	})

	t.Run("zeroIsStored", func(t *testing.T) {
		l := New([]int{1}, -1)

		got, err := l.Get(1) // индекс вне границ

		assert.ErrorIs(t, err, IndexOutOfRange)
		assert.Equal(t, -1, got)
	})
}

// New не делит массив с вызывающей стороной: изменения переданного среза не доходят до
// списка, и наоборот.
func TestNewCopiesSource(t *testing.T) {
	source := []int{1, 2}
	l := New(source, 0)

	source[0] = 9

	assert.Equal(t, []int{9, 2}, source)
	assert.Equal(t, []int{1, 2}, l.List())
}

// List отдаёт внутренний массив напрямую: изменение полученного среза видно списку.
func TestListSharesInternalSlice(t *testing.T) {
	l := New([]int{1, 2}, 0)

	l.List()[0] = 9

	assert.Equal(t, []int{9, 2}, l.List())
}

func TestListMap(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  map[int]uint
	}{
		{
			name:  "TestListMap_countsRepeats",
			items: []int{1, 2, 1, 3, 1},
			want:  map[int]uint{1: 3, 2: 1, 3: 1},
		},
		{
			name:  "TestListMap_allSameValue",
			items: []int{7, 7, 7},
			want:  map[int]uint{7: 3},
		},
		{
			name:  "TestListMap_emptyList",
			items: []int{},
			want:  map[int]uint{},
		},
		{name: "TestListMap_nilList", items: nil, want: map[int]uint{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Map())
		})
	}
}

func TestListSet(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  map[int]bool
	}{
		{
			name:  "TestListSet_deduplicates",
			items: []int{1, 2, 1, 3},
			want:  map[int]bool{1: true, 2: true, 3: true},
		},
		{
			name:  "TestListSet_emptyList",
			items: []int{},
			want:  map[int]bool{},
		},
		{name: "TestListSet_nilList", items: nil, want: map[int]bool{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Set())
		})
	}
}

func TestListLen(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  int
	}{
		{name: "TestListLen_severalItems", items: []int{1, 2, 3}, want: 3},
		{name: "TestListLen_singleItem", items: []int{1}, want: 1},
		{name: "TestListLen_emptyList", items: []int{}, want: 0},
		{name: "TestListLen_nilList", items: nil, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Len())
		})
	}
}

// Cap — ёмкость внутреннего среза: она может превышать Len после Remove.
func TestListCap(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  int
	}{
		{name: "TestListCap_exactSlice", items: []int{1, 2, 3}, want: 3},
		{name: "TestListCap_emptyList", items: []int{}, want: 0},
		{name: "TestListCap_nilList", items: nil, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Cap())
		})
	}

	t.Run("TestListCap_afterRemove", func(t *testing.T) {
		l := New([]int{1, 2, 3, 4}, 0)

		assert.NoError(t, l.Remove(1))

		assert.Equal(t, 3, l.Len())
		assert.Equal(t, 4, l.Cap()) // ёмкость остаётся, срез только сдвинулся
	})
}

func TestListGet(t *testing.T) {
	tests := []struct {
		name    string
		items   []int
		zero    int
		index   int
		want    int
		wantErr error
	}{
		{name: "TestListGet_head", items: []int{1, 2, 3}, zero: 0, index: 0, want: 1},
		{name: "TestListGet_middle", items: []int{1, 2, 3}, zero: 0, index: 1, want: 2},
		{name: "TestListGet_last", items: []int{1, 2, 3}, zero: 0, index: 2, want: 3},
		{name: "TestListGet_negativeIndex", items: []int{1, 2, 3}, zero: -1, index: -1, want: -1, wantErr: IndexOutOfRange},
		{name: "TestListGet_equalLength", items: []int{1, 2, 3}, zero: -1, index: 3, want: -1, wantErr: IndexOutOfRange},
		{name: "TestListGet_emptyList", items: []int{}, zero: -1, index: 0, want: -1, wantErr: IndexOutOfRange},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := New(test.items, test.zero).Get(test.index)

			if test.wantErr != nil {
				assert.ErrorIs(t, err, test.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, test.want, got)
		})
	}
}

func TestListAppend(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		value int
		want  []int
	}{
		{name: "TestListAppend_severalValues", items: []int{1}, value: 2, want: []int{1, 2}},
		{name: "TestListAppend_toEmptyList", items: []int{}, value: 1, want: []int{1}},
		{name: "TestListAppend_nilList", items: nil, value: 1, want: []int{1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(test.items, 0)

			l.Append(test.value)

			assert.Equal(t, test.want, l.List())
			assert.Equal(t, len(test.want), l.Len())
		})
	}

	t.Run("TestListAppend_inOrder", func(t *testing.T) {
		l := New[int](nil, 0)

		for i := range 3 {
			l.Append(i)
		}

		assert.Equal(t, []int{0, 1, 2}, l.List())
	})

	t.Run("TestListAppend_growsWhenCapacityIsFull", func(t *testing.T) {
		l := New(make([]int, 0, 2), 0)

		l.Append(1)
		l.Append(2)

		// Ёмкость исчерпана: следующий Append выделяет новый массив, и ёмкость уже не 2.
		l.Append(3)

		assert.Equal(t, []int{1, 2, 3}, l.List())
		assert.Equal(t, 3, l.Len())
		assert.Greater(t, l.Cap(), 2)
	})
}

func TestListPop(t *testing.T) {
	tests := []struct {
		name    string
		items   []int
		zero    int
		index   int
		want    int
		wantErr error
	}{
		{name: "TestListPop_head", items: []int{1, 2, 3}, zero: 0, index: 0, want: 1},
		{name: "TestListPop_tail", items: []int{1, 2, 3}, zero: 0, index: 2, want: 3},
		{name: "TestListPop_negativeIndex", items: []int{1, 2, 3}, zero: -1, index: -1, want: -1, wantErr: IndexOutOfRange},
		{name: "TestListPop_equalLength", items: []int{1, 2, 3}, zero: -1, index: 3, want: -1, wantErr: IndexOutOfRange},
		{name: "TestListPop_emptyList", items: []int{}, zero: -1, index: 0, want: -1, wantErr: IndexOutOfRange},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(test.items, test.zero)

			got, err := l.Pop(test.index)

			if test.wantErr != nil {
				assert.ErrorIs(t, err, test.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, test.want, got)
			// Pop не удаляет элемент: для удаления есть Remove.
			assert.Equal(t, test.items, l.List())
		})
	}
}

func TestListCount(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		value int
		want  int
	}{
		{name: "TestListCount_severalOccurrences", items: []int{1, 2, 1, 1}, value: 1, want: 3},
		{name: "TestListCount_singleOccurrence", items: []int{1, 2, 3}, value: 2, want: 1},
		{name: "TestListCount_notFound", items: []int{1, 2}, value: 9, want: 0},
		{name: "TestListCount_emptyList", items: []int{}, value: 1, want: 0},
		{name: "TestListCount_nilList", items: nil, value: 1, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Count(test.value))
		})
	}
}

func TestListContains(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		value int
		want  bool
	}{
		{name: "TestListContains_head", items: []int{1, 2, 3}, value: 1, want: true},
		{name: "TestListContains_tail", items: []int{1, 2, 3}, value: 3, want: true},
		{name: "TestListContains_notFound", items: []int{1, 2, 3}, value: 9, want: false},
		{name: "TestListContains_emptyList", items: []int{}, value: 1, want: false},
		{name: "TestListContains_nilList", items: nil, value: 1, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items, 0).Contains(test.value))
		})
	}
}

func TestListIntersect(t *testing.T) {
	tests := []struct {
		name   string
		items  []int
		others [][]int
		want   []int
	}{
		{
			name:   "TestListIntersect_twoLists",
			items:  []int{1, 2, 3},
			others: [][]int{{2, 3, 4}},
			want:   []int{2, 3},
		},
		{
			name:   "TestListIntersect_multipleLists",
			items:  []int{1, 2, 3, 4},
			others: [][]int{{2, 3, 4}, {3, 4, 5}},
			want:   []int{3, 4},
		},
		{
			name:   "TestListIntersect_deduplicatesResult",
			items:  []int{1, 1, 2, 2},
			others: [][]int{{1, 2}},
			want:   []int{1, 2},
		},
		{
			name:   "TestListIntersect_keepsFirstOccurrenceOrder",
			items:  []int{3, 1, 2},
			others: [][]int{{2, 3, 1}},
			want:   []int{3, 1, 2},
		},
		{
			name:   "TestListIntersect_withoutArgs",
			items:  []int{1, 2, 1},
			others: nil,
			want:   []int{1, 2},
		},
		{
			name:   "TestListIntersect_noCommonValues",
			items:  []int{1, 2},
			others: [][]int{{3}},
			want:   []int{},
		},
		{
			name:   "TestListIntersect_emptyOtherList",
			items:  []int{1, 2},
			others: [][]int{{}},
			want:   []int{},
		},
		{
			name:   "TestListIntersect_emptyReceiver",
			items:  []int{},
			others: [][]int{{1}},
			want:   []int{},
		},
		{
			name:   "TestListIntersect_nilOtherList",
			items:  []int{1},
			others: [][]int{nil},
			want:   []int{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(slices.Clone(test.items), 0)

			others := make([]Lister[int], len(test.others))
			for i, items := range test.others {
				others[i] = New(items, 0)
			}

			got := l.Intersect(others...)

			assert.Equal(t, test.want, got.List())
			assert.Equal(t, test.items, l.List())
		})
	}
}

func TestListExtend(t *testing.T) {
	tests := []struct {
		name   string
		items  []int
		values []int
		want   []int
	}{
		{name: "TestListExtend_severalValues", items: []int{1, 2}, values: []int{3, 4}, want: []int{1, 2, 3, 4}},
		{name: "TestListExtend_emptyValues", items: []int{1, 2}, values: []int{}, want: []int{1, 2}},
		{name: "TestListExtend_nilValues", items: []int{1, 2}, values: nil, want: []int{1, 2}},
		{name: "TestListExtend_intoEmptyList", items: []int{}, values: []int{1, 2}, want: []int{1, 2}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(slices.Clone(test.items), 0)

			l.Extend(New(test.values, 0))

			assert.Equal(t, test.want, l.List())
		})
	}
}

// Extend копирует значения, а не делит с источником массив: последующие изменения
// списка-источника не затрагивают список-получатель.
func TestListExtendCopiesValues(t *testing.T) {
	source := New([]int{3, 4}, 0)
	l := New([]int{1, 2}, 0)

	l.Extend(source)
	source.Append(9)

	assert.Equal(t, []int{1, 2, 3, 4}, l.List())
	assert.Equal(t, []int{3, 4, 9}, source.List())
}

// Extend сам с собой удваивает список; без копии на входе append записал бы элементы
// поверх тех же ячеек, из которых их читает.
func TestListExtendSelf(t *testing.T) {
	l := New([]int{1, 2}, 0)

	l.Extend(l)

	assert.Equal(t, []int{1, 2, 1, 2}, l.List())
}

func TestListInsert(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  []int
		index int
		value int
	}{
		{name: "TestListInsert_middle", items: []int{1, 2, 3}, index: 1, value: 9, want: []int{1, 9, 2, 3}},
		{name: "TestListInsert_head", items: []int{1, 2, 3}, index: 0, value: 9, want: []int{9, 1, 2, 3}},
		{name: "TestListInsert_tail", items: []int{1, 2, 3}, index: 3, value: 9, want: []int{1, 2, 3, 9}},
		{name: "TestListInsert_beyondLength", items: []int{1, 2, 3}, index: 10, value: 9, want: []int{1, 2, 3, 9}},
		{name: "TestListInsert_negativeIndex", items: []int{1, 2, 3}, index: -5, value: 9, want: []int{9, 1, 2, 3}},
		{name: "TestListInsert_emptyList", items: []int{}, index: 0, value: 9, want: []int{9}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(slices.Clone(test.items), 0)

			l.Insert(test.index, test.value)

			assert.Equal(t, test.want, l.List())
		})
	}
}

func TestListRemove(t *testing.T) {
	tests := []struct {
		wantErr error
		name    string
		items   []int
		want    []int
		value   int
	}{
		{name: "TestListRemove_middle", items: []int{1, 2, 3}, value: 2, want: []int{1, 3}, wantErr: nil},
		{name: "TestListRemove_head", items: []int{1, 2, 3}, value: 1, want: []int{2, 3}, wantErr: nil},
		{name: "TestListRemove_tail", items: []int{1, 2, 3}, value: 3, want: []int{1, 2}, wantErr: nil},
		{name: "TestListRemove_onlyFirstOccurrence", items: []int{1, 2, 1}, value: 1, want: []int{2, 1}, wantErr: nil},
		{name: "TestListRemove_notFound", items: []int{1, 2}, value: 9, want: []int{1, 2}, wantErr: ValueNotFound},
		{name: "TestListRemove_emptyList", items: []int{}, value: 1, want: []int{}, wantErr: ValueNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := New(slices.Clone(test.items), 0)

			err := l.Remove(test.value)

			if test.wantErr != nil {
				assert.ErrorIs(t, err, test.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, test.want, l.List())
		})
	}
}

func TestIsValidIndex(t *testing.T) {
	tests := []struct {
		name   string
		index  int
		length int
		want   bool
	}{
		{name: "TestIsValidIndex_first", index: 0, length: 3, want: true},
		{name: "TestIsValidIndex_last", index: 2, length: 3, want: true},
		{name: "TestIsValidIndex_negative", index: -1, length: 3, want: false},
		{name: "TestIsValidIndex_equalLength", index: 3, length: 3, want: false},
		{name: "TestIsValidIndex_emptySlice", index: 0, length: 0, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, IsValidIndex(test.index, test.length))
		})
	}
}
