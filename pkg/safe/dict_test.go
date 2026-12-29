package safe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDictKeepsMapByReference(t *testing.T) {
	source := map[int]any{1: "a"}
	dic := NewDict(source)

	source[2] = "b"
	dic.Map()[3] = "c" // cloning inside

	assert.Equal(t, map[int]any{1: "a", 2: "b"}, source)
	assert.Equal(t, 2, dic.Len())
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
			assert.ElementsMatch(t, test.want, NewDict(test.items).Keys())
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
			assert.ElementsMatch(t, test.want, NewDict(test.items).Values())
		})
	}
}

func TestDictLen(t *testing.T) {
	tests := []struct {
		name  string
		items map[int]any
		want  int
	}{
		{name: "TestDictLen_severalPairs", items: map[int]any{1: "a", 2: "b"}, want: 2},
		{name: "TestDictLen_emptyDict", items: map[int]any{}, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, NewDict(test.items).Len())
		})
	}
}

func TestDictGet(t *testing.T) {
	tests := []struct {
		name      string
		items     map[int]any
		key       int
		wantValue any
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
			value, ok := NewDict(test.items).Get(test.key)

			assert.Equal(t, test.wantValue, value)
			assert.Equal(t, test.wantOK, ok)
		})
	}
}

func TestDictIntersect(t *testing.T) {
	tests := []struct {
		name  string
		items map[int]any
		maps  []map[int]any
		want  map[int]any
	}{
		{
			name: "TestDictIntersect_twoMaps", items: map[int]any{1: "a", 2: "b", 3: "c"},
			maps: []map[int]any{{2: "x", 3: "y", 4: "z"}}, want: map[int]any{2: "b", 3: "c"},
		},
		{
			name: "TestDictIntersect_multipleMaps", items: map[int]any{1: "a", 2: "b", 3: "c"},
			maps: []map[int]any{{2: "x", 3: "y"}, {3: "z"}}, want: map[int]any{3: "c"},
		},
		{
			name: "TestDictIntersect_receiverValuesWin", items: map[int]any{1: "a"},
			maps: []map[int]any{{1: "other"}}, want: map[int]any{1: "a"},
		},
		{
			name: "TestDictIntersect_withoutArgs", items: map[int]any{1: "a", 2: "b"},
			maps: nil, want: map[int]any{1: "a", 2: "b"},
		},
		{
			name: "TestDictIntersect_noCommonKeys", items: map[int]any{1: "a"},
			maps: []map[int]any{{2: "b"}}, want: map[int]any{},
		},
		{
			name: "TestDictIntersect_emptyOtherMap", items: map[int]any{1: "a"},
			maps: []map[int]any{{}}, want: map[int]any{},
		},
		{
			name: "TestDictIntersect_emptyReceiver", items: map[int]any{},
			maps: []map[int]any{{1: "a"}}, want: map[int]any{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dic := NewDict(test.items)
			assert.Equal(t, test.want, dic.Intersect(test.maps...))
			assert.Equal(t, test.items, dic.Map())
		})
	}
}

// Значения any держат несравнимый динамический тип: пересечение идёт по ключам и не должно
// паниковать.
func TestDictIntersect_uncomparableValues(t *testing.T) {
	dic := NewDict(map[int]any{1: []int{1}, 2: []int{2}})

	assert.Equal(t, map[int]any{1: []int{1}}, dic.Intersect(map[int]any{1: []int{9}}))
}

// Результат — новая карта: её изменения не должны затрагивать ни словарь, ни maps-аргументы.
func TestDictIntersect_resultIsNewMap(t *testing.T) {
	receiver := map[int]any{1: "a", 2: "b"}
	other := map[int]any{1: "other"}

	got := NewDict(receiver).Intersect(other)
	got[1] = "changed"
	got[9] = "new"

	assert.Equal(t, map[int]any{1: "a", 2: "b"}, receiver)
	assert.Equal(t, map[int]any{1: "other"}, other)
}
