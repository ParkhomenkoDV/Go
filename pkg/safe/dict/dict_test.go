package dict

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		source := map[int]any{1: "a"}
		dic := New(source)

		source[2] = "b"
		dic.Map()[3] = "c" // cloning inside

		assert.Equal(t, map[int]any{1: "a", 2: "b"}, source)
		assert.Equal(t, 2, dic.Len())
	})

	t.Run("nil", func(t *testing.T) {
		dic := New[int](nil)
		assert.Equal(t, 0, dic.Len())
		dic.Set(1, "a") // не должно паниковать
		assert.Equal(t, 1, dic.Len())
	})
}

func TestDictKeys(t *testing.T) {
	tests := []struct {
		name  string
		items map[int]any
		want  []int
	}{
		{name: "TestDictKeys_severalKeys", items: map[int]any{1: "a", 2: "b"}, want: []int{1, 2}},
		{name: "TestDictKeys_singleKey", items: map[int]any{7: "a"}, want: []int{7}},
		{name: "TestDictKeys_emptyDict", items: map[int]any{}, want: []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Порядок обхода map не определен, поэтому сравнивается набор элементов.
			assert.ElementsMatch(t, test.want, New(test.items).Keys())
		})
	}
}

func TestDictValues(t *testing.T) {
	tests := []struct {
		name  string
		items map[int]any
		want  []any
	}{
		{name: "TestDictValues_severalValues", items: map[int]any{1: "a", 2: "b"}, want: []any{"a", "b"}},
		{name: "TestDictValues_mixedTypes", items: map[int]any{1: "a", 2: 3}, want: []any{"a", 3}},
		{name: "TestDictValues_emptyDict", items: map[int]any{}, want: []any{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.ElementsMatch(t, test.want, New(test.items).Values())
		})
	}
}

func TestDictLen(t *testing.T) {
	tests := []struct {
		items map[int]any
		name  string
		want  int
	}{
		{name: "TestDictLen_severalPairs", items: map[int]any{1: "a", 2: "b"}, want: 2},
		{name: "TestDictLen_emptyDict", items: map[int]any{}, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, New(test.items).Len())
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		wantValue any
		items     map[int]any
		name      string
		key       int
		wantOK    bool
	}{
		{name: "TestDictGet_existingKey", items: map[int]any{1: "a", 2: 3}, key: 2, wantValue: 3, wantOK: true},
		{name: "TestDictGet_missingKey", items: map[int]any{1: "a"}, key: 7, wantValue: nil, wantOK: false},
		{name: "TestDictGet_emptyDict", items: map[int]any{}, key: 1, wantValue: nil, wantOK: false},
		// Ключ существует со значением nil: ok отличает его от отсутствующего ключа.
		{name: "TestDictGet_nilValue", items: map[int]any{1: nil}, key: 1, wantValue: nil, wantOK: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, ok := New(test.items).Get(test.key)

			assert.Equal(t, test.wantValue, value)
			assert.Equal(t, test.wantOK, ok)
		})
	}
}

func TestSet(t *testing.T) {
	t.Run("insert", func(t *testing.T) {
		dic := New[int](nil)
		dic.Set(1, "a")
		got, ok := dic.Get(1)
		assert.True(t, ok)
		assert.Equal(t, "a", got)
	})

	t.Run("overwrite", func(t *testing.T) {
		dic := New(map[int]any{1: "a"})
		dic.Set(1, "b")
		got, _ := dic.Get(1)
		assert.Equal(t, "b", got)
		assert.Equal(t, 1, dic.Len())
	})

	t.Run("insert_nilValue", func(t *testing.T) {
		dic := New[int](nil)
		dic.Set(1, nil)
		got, ok := dic.Get(1)
		assert.True(t, ok)
		assert.Nil(t, got)
	})
}

func TestDictUpdate(t *testing.T) {
	tests := []struct {
		name    string
		items   map[int]any
		others  []map[int]any
		want    map[int]any
		wantLen int // длина словаря-получателя после Update
	}{
		{
			name:    "TestDictUpdate_addsNewKeys",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{2: "b"}},
			want:    map[int]any{1: "a", 2: "b"},
			wantLen: 2,
		},
		{
			name:    "TestDictUpdate_overwritesByKey",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{1: "b"}},
			want:    map[int]any{1: "b"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_severalDicts",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{2: "b"}, {3: "c"}},
			want:    map[int]any{1: "a", 2: "b", 3: "c"},
			wantLen: 3,
		},
		{
			name:    "TestDictUpdate_lastDictWins",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{1: "b"}, {1: "c"}},
			want:    map[int]any{1: "c"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_emptyOtherDict",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{}},
			want:    map[int]any{1: "a"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_nilOtherDict",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{nil},
			want:    map[int]any{1: "a"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_noArgs",
			items:   map[int]any{1: "a"},
			others:  nil,
			want:    map[int]any{1: "a"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_emptyReceiver",
			items:   map[int]any{},
			others:  []map[int]any{{1: "a"}},
			want:    map[int]any{1: "a"},
			wantLen: 1,
		},
		{
			name:    "TestDictUpdate_mixedValueTypes",
			items:   map[int]any{1: "a"},
			others:  []map[int]any{{2: 3, 4: nil, 5: []int{5}}},
			want:    map[int]any{1: "a", 2: 3, 4: nil, 5: []int{5}},
			wantLen: 4,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dic := New(test.items)

			others := make([]Dicter[int], len(test.others))
			for i, m := range test.others {
				others[i] = New(m)
			}
			dic.Update(others...)

			assert.Equal(t, test.want, dic.Map())
			assert.Equal(t, test.wantLen, dic.Len())
		})
	}
}

// Update копирует пары из чужого словаря: значения any могут держать несравнимый тип,
// копирование идёт целиком и не должно паниковать.
func TestDictUpdate_uncomparableValues(t *testing.T) {
	dic := New[int](nil)

	dic.Update(New(map[int]any{1: []int{1}}))

	got, ok := dic.Get(1)
	assert.True(t, ok)
	assert.Equal(t, []int{1}, got)
}

func TestDictIntersect(t *testing.T) {
	tests := []struct {
		items  map[int]any
		want   map[int]any
		name   string
		others []map[int]any
	}{
		{
			name:   "TestDictIntersect_twoMaps",
			items:  map[int]any{1: "a", 2: "b", 3: "c"},
			others: []map[int]any{{2: "x", 3: "y", 4: "z"}},
			want:   map[int]any{2: "b", 3: "c"},
		},
		{
			name:   "TestDictIntersect_multipleMaps",
			items:  map[int]any{1: "a", 2: "b", 3: "c"},
			others: []map[int]any{{2: "x", 3: "y"}, {3: "z"}},
			want:   map[int]any{3: "c"},
		},
		{
			name:   "TestDictIntersect_receiverValuesWin",
			items:  map[int]any{1: "a"},
			others: []map[int]any{{1: "other"}},
			want:   map[int]any{1: "a"},
		},
		{
			name:   "TestDictIntersect_withoutArgs",
			items:  map[int]any{1: "a", 2: "b"},
			others: nil,
			want:   map[int]any{1: "a", 2: "b"},
		},
		{
			name:   "TestDictIntersect_noCommonKeys",
			items:  map[int]any{1: "a"},
			others: []map[int]any{{2: "b"}},
			want:   map[int]any{},
		},
		{
			name:   "TestDictIntersect_emptyOtherMap",
			items:  map[int]any{1: "a"},
			others: []map[int]any{{}},
			want:   map[int]any{},
		},
		{
			name:   "TestDictIntersect_emptyReceiver",
			items:  map[int]any{},
			others: []map[int]any{{1: "a"}},
			want:   map[int]any{},
		},
		{
			name:   "TestDictIntersect_nilOtherDict",
			items:  map[int]any{1: "a"},
			others: []map[int]any{nil}, // New(nil) → пустой словарь
			want:   map[int]any{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dic := New(test.items)

			others := make([]Dicter[int], len(test.others))
			for i, m := range test.others {
				others[i] = New(m)
			}

			assert.Equal(t, test.want, dic.Intersect(others...).Map())
			assert.Equal(t, test.items, dic.Map())
		})
	}
}

// Значения any держат несравнимый динамический тип: пересечение идёт по ключам и не должно
// паниковать.
func TestDictIntersect_uncomparableValues(t *testing.T) {
	dic := New(map[int]any{1: []int{1}, 2: []int{2}})

	got := dic.Intersect(New(map[int]any{1: []int{9}}))

	assert.Equal(t, map[int]any{1: []int{1}}, got.Map())
}

// Результат — новый словарь: его изменения не должны затрагивать ни словарь-получатель,
// ни словари-аргументы.
func TestDictIntersect_resultIsNewDict(t *testing.T) {
	receiver := map[int]any{1: "a", 2: "b"}
	other := map[int]any{1: "other"}

	got := New(receiver).Intersect(New(other)).Map()
	got[1] = "changed"
	got[9] = "new"

	assert.Equal(t, map[int]any{1: "a", 2: "b"}, receiver)
	assert.Equal(t, map[int]any{1: "other"}, other)
}
