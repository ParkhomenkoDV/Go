package list

import (
	"errors"
	"slices"

	"github.com/ParkhomenkoDV/Go/pkg/safe/types"
)

var (
	// IndexOutOfRange — индекс вне диапазона [0, Len).
	IndexOutOfRange = errors.New("indexOutOfRange")
	// ValueNotFound — в списке нет ни одного элемента, равного искомому значению.
	ValueNotFound = errors.New("valueNotFound")
)

// Lister — список значений T с доступом по индексу, приведением к множеству и частотам,
// вставкой, удалением и пересечением. Повторяющиеся значения допустимы, уникальность
// требуется только у результатов Map, Set и Intersect.
type Lister[T types.Hashable] interface {
	// List — базовый срез списка; передаётся по ссылке, его изменения видны списку.
	List() []T
	// Map — сколько раз каждое значение встречается в списке.
	Map() map[T]uint
	// Set — различные значения списка без порядка.
	Set() map[T]bool
	// Len — количество элементов списка.
	Len() int
	// Cap — ёмкость внутреннего среза.
	Cap() int

	// Get — элемент по индексу; вне границ нулевое значение T и IndexOutOfRange.
	Get(int) (T, error)

	// Append — добавляет значение в конец списка.
	Append(T)
	// Insert — вставляет значение по индексу, сдвигая последующие элементы вправо.
	Insert(int, T)
	// Extend — добавляет все элементы values в конец списка в их исходном порядке.
	Extend([]T)

	// Remove — удаляет первое вхождение значения; ValueNotFound, если значения в списке нет.
	Remove(T) error
	// Pop — элемент по индексу, не удаляя его из списка.
	Pop(int) (T, error)

	// Index — индекс первого вхождения значения либо -1, если значения в списке нет.
	Index(T) int
	// Count — сколько раз значение встречается в списке.
	Count(T) int
	// Contains — есть ли значение в списке.
	Contains(T) bool

	// Intersect — пересечение списка со всеми переданными списками.
	Intersect(...Lister[T]) Lister[T]
}

// list — реализация Lister на обычном срезе: список хранится по ссылке, а не копией,
// а zero подставляется как значение по умолчанию в Get и Pop.
type list[T types.Hashable] struct {
	l    []T // main list
	zero T   // default value
}

var _ Lister[int] = (*list[int])(nil) // compile-time проверка

// New — создает список поверх готового среза l, не копируя его: Append и Extend могут
// менять данные вызывающего. zero — нулевое значение нужного типа T, его возвращают Get и Pop
// при выходе индекса за границы.
func New[T types.Hashable](l []T, zero T) *list[T] {
	return &list[T]{
		l:    slices.Clone(l),
		zero: zero,
	}
}

// List — отдает внутренний срез напрямую, без копирования.
func (l *list[T]) List() []T {
	return l.l
}

// Map — один проход по списку, каждый вызов создает новую map вместимостью len(l.l).
func (l *list[T]) Map() (m map[T]uint) {
	m = make(map[T]uint, len(l.l))
	for i := range l.l {
		m[l.l[i]]++
	}
	return m
}

// Set — один проход по списку, каждый вызов создает новую map вместимостью len(l.l).
func (l *list[T]) Set() (set map[T]bool) {
	set = make(map[T]bool, len(l.l))
	for i := range l.l {
		set[l.l[i]] = true
	}
	return set
}

// Len — число элементов списка.
func (l *list[T]) Len() int {
	return len(l.l)
}

// Cap — ёмкость внутреннего среза: до неё Append и Extend не выделяют новый массив.
func (l *list[T]) Cap() int {
	return cap(l.l)
}

// Get — читает элемент по индексу; вместо паники при выходе за границы отдаёт l.zero и
// IndexOutOfRange.
func (l *list[T]) Get(index int) (T, error) {
	if !IsValidIndex(index, len(l.l)) {
		return l.zero, IndexOutOfRange
	}
	return l.l[index], nil
}

// Append — дописывает value в конец, выделяя новый массив при нехватке емкости.
func (l *list[T]) Append(value T) {
	l.l = append(l.l, value)
}

// Insert — вставка значения по индексу index со сдвигом идущих следом элементов вправо.
//
// Выход index за границы ошибкой не является: отрицательный index прижимается к началу списка,
// index больше длины — значение дописывается в конец.
func (l *list[T]) Insert(index int, value T) {
	l.l = slices.Insert(l.l, min(max(index, 0), len(l.l)), value)
}

// Extend — дописывает в конец списка все элементы values в их исходном порядке.
func (l *list[T]) Extend(values []T) {
	l.l = append(l.l, values...)
}

// Remove — удаляет первое вхождение value, возвращая ValueNotFound если значения в списке нет.
func (l *list[T]) Remove(value T) error {
	index := l.Index(value)
	if index < 0 {
		return ValueNotFound
	}
	l.l = slices.Delete(l.l, index, index+1)
	return nil
}

// Pop — читает элемент по индексу, как Get, и не удаляет его из списка: за удаление отвечает
// Remove.
func (l *list[T]) Pop(index int) (T, error) {
	if !IsValidIndex(index, len(l.l)) {
		return l.zero, IndexOutOfRange
	}
	return l.l[index], nil
}

// Index — линейный поиск первого вхождения, O(len(l.l)); -1 если значения нет.
func (l *list[T]) Index(value T) int {
	for i := range l.l {
		if l.l[i] == value {
			return i
		}
	}
	return -1
}

// Count — линейный подсчет всех вхождений, O(len(l.l)).
func (l *list[T]) Count(value T) (n int) {
	for i := range l.l {
		if l.l[i] == value {
			n++
		}
	}
	return n
}

// Contains — линейная проверка через slices.Contains; при повторяющихся проверках одного
// списка выгоднее один раз построить Set.
func (l *list[T]) Contains(value T) bool {
	return slices.Contains(l.l, value)
}

// Intersect — пересечение списка со всеми lists: элементы l.l, встречающиеся в каждом из lists.
//
// Возвращается новый список без дублей, в порядке первого вхождения в l.l; исходные списки
// не изменяются. Без аргументов возвращает все различные элементы l.l.
//
// Каждый lists сворачивается в множество один раз, поэтому сложность — O(len(l.l) + суммарная
// длина lists).
func (l *list[T]) Intersect(lists ...Lister[T]) Lister[T] {
	sets := make([]map[T]bool, len(lists))
	for i, other := range lists {
		sets[i] = New(other.List(), l.zero).Set()
	}

	result := make([]T, 0, len(l.l))
	seen := make(map[T]bool, len(l.l)) // рассмотренные значения в ответе не повторяются
	for _, value := range l.l {
		if seen[value] {
			continue
		}
		seen[value] = true

		inAll := true
		for _, set := range sets {
			if !set[value] {
				inAll = false
				break
			}
		}
		if inAll {
			result = append(result, value)
		}
	}
	return &list[T]{l: result}
}

// IsValidIndex — проверка на выход индекса за границы.
func IsValidIndex(i, length int) bool {
	return 0 <= i && i < length
}
