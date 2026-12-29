package dict

import (
	"maps"

	"github.com/ParkhomenkoDV/Go/pkg/safe/types"
)

// Dicter — словарь сопоставлений значения T с произвольным значением;
// порядок ключей и значений не определен.
type Dicter[T types.Hashable] interface {
	// Map — внутренняя карта словаря.
	Map() map[T]any
	// Keys — все ключи словаря.
	Keys() []T
	// Values — все значения словаря.
	Values() []any
	// Len — количество пар в словаре.
	Len() int

	// Get — значение по ключу; если ключа в словаре нет, возвращаются nil и false.
	Get(T) (any, bool)

	// Set - установка значения по ключу.
	Set(T, any)
	// Update - расширение пар из переданных словарей.
	Update(...Dicter[T])

	// Intersect — пересечение словаря со всеми maps по ключам.
	Intersect(...Dicter[T]) Dicter[T]
}

// dict — реализация Dicter поверх map: карта хранится по ссылке, а не копией.
type dict[T types.Hashable] struct {
	d map[T]any
}

var _ Dicter[int] = (*dict[int])(nil) // compile-time проверка

// New — создает словарь поверх готовой карты d, копируя ее.
func New[T types.Hashable](d map[T]any) Dicter[T] {
	if d == nil {
		return &dict[T]{d: make(map[T]any, 0)}
	}
	return &dict[T]{d: maps.Clone(d)}
}

// Map — отдаёт внутреннюю карту напрямую, без копирования.
func (d *dict[T]) Map() map[T]any {
	return d.d
}

// Keys — один проход по карте, каждый ключ становится элементом нового среза.
func (d *dict[T]) Keys() (keys []T) {
	keys = make([]T, 0, len(d.d))
	for key := range d.d {
		keys = append(keys, key)
	}
	return keys
}

// Values — один проход по карте, каждое значение становится элементом нового среза.
func (d *dict[T]) Values() (values []any) {
	values = make([]any, 0, len(d.d))
	for _, value := range d.d {
		values = append(values, value)
	}
	return values
}

// Len — число элементов словаря.
func (d *dict[T]) Len() int {
	return len(d.d)
}

// Get — один поиск по карте.
func (d *dict[T]) Get(key T) (any, bool) {
	value, ok := d.d[key]
	return value, ok
}

func (d *dict[T]) Set(key T, value any) {
	d.d[key] = value
}

func (d *dict[T]) Update(ds ...Dicter[T]) {
	for _, another := range ds {
		maps.Copy(d.d, another.Map())
	}
}

// Intersect — пересечение словаря со всеми maps по ключам: в результат попадают пары d, ключи
// которых встречаются в каждом из maps, со значениями словаря-получателя.
//
// Значения не сравниваются: any может держать несравнимый динамический тип (срез, карту,
// функцию), а сравнение такого по == паникует. Возвращается новая карта, исходные не
// изменяются; без аргументов возвращается копия d. Сложность — O(Len() * len(maps)), каждое
// maps используется как готовое множество ключей.
func (d *dict[T]) Intersect(ds ...Dicter[T]) Dicter[T] {
	result := make(map[T]any, len(d.d))
	for key, value := range d.d {
		inAll := true
		for _, another := range ds {
			if _, ok := another.Get(key); !ok {
				inAll = false
				break
			}
		}
		if inAll {
			result[key] = value
		}
	}
	return &dict[T]{d: result}
}
