package list

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListInsert(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		index int
		value int
		want  []int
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
			l := NewList(slices.Clone(test.items), 0)

			l.Insert(test.index, test.value)

			assert.Equal(t, test.want, l.List())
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
		{name: "TestListExtend_intoEmptyList", items: []int{}, values: []int{1, 2}, want: []int{1, 2}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewList(slices.Clone(test.items), 0)

			l.Extend(test.values)

			assert.Equal(t, test.want, l.List())
		})
	}
}

func TestListRemove(t *testing.T) {
	tests := []struct {
		name    string
		items   []int
		value   int
		want    []int
		wantErr error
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
			l := NewList(slices.Clone(test.items), 0)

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

func TestListIntersect(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		lists [][]int
		want  []int
	}{
		{name: "TestListIntersect_twoLists", items: []int{1, 2, 3}, lists: [][]int{{2, 3, 4}}, want: []int{2, 3}},
		{name: "TestListIntersect_orderOfReceiver", items: []int{3, 1, 2}, lists: [][]int{{1, 2, 3}}, want: []int{3, 1, 2}},
		{name: "TestListIntersect_multipleLists", items: []int{1, 2, 3}, lists: [][]int{{2, 3}, {3, 4}}, want: []int{3}},
		{name: "TestListIntersect_withoutDuplicates", items: []int{1, 1, 2}, lists: [][]int{{1, 2}}, want: []int{1, 2}},
		{name: "TestListIntersect_withoutArgs", items: []int{1, 2, 1}, lists: nil, want: []int{1, 2}},
		{name: "TestListIntersect_noCommonValues", items: []int{1, 2}, lists: [][]int{{3, 4}}, want: []int{}},
		{name: "TestListIntersect_emptyOtherList", items: []int{1, 2}, lists: [][]int{{}}, want: []int{}},
		{name: "TestListIntersect_emptyReceiver", items: []int{}, lists: [][]int{{1}}, want: []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := NewList(slices.Clone(test.items), 0)

			assert.Equal(t, test.want, l.Intersect(test.lists...))
			assert.Equal(t, test.items, l.List())
		})
	}
}

func TestListIntersect_sourceListsAreUntouched(t *testing.T) {
	receiver := []int{1, 2, 3}
	other := []int{2, 3, 4}

	got := NewList(receiver, 0).Intersect(other)

	assert.Equal(t, []int{2, 3}, got)
	assert.Equal(t, []int{1, 2, 3}, receiver)
	assert.Equal(t, []int{2, 3, 4}, other)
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
