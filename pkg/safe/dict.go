package safe

import "maps"

// Dicter — словарь сопоставлений значения T с произвольным значением;
// порядок ключей и значений не определен.
type Dicter[T hashable] interface {
	// Map — внутренняя карта словаря.
	Map() map[T]any
	// Keys — все ключи словаря.
	Keys() []T
	// Values — все значения словаря.
	Values() []any
	// Len — количество пар в словаре.
	Len() int

	// Get — значение по ключу; если ключа в словаре нет, возвращаются nil и false. Динамический
	// тип значения проверяет вызывающий код.
	Get(T) (any, bool)

	Set(T, any)

	// Intersect — пересечение словаря со всеми maps по ключам.
	Intersect(...map[T]any) map[T]any
}

// dict — реализация Dicter поверх map: карта хранится по ссылке, а не копией.
type dict[T hashable] struct {
	d map[T]any
}

var _ Dicter[int] = (*dict[int])(nil) // compile-time проверка

// NewDict — создает словарь поверх готовой карты d, копируя ее.
func NewDict[T hashable](d map[T]any) *dict[T] {
	return &dict[T]{
		d: maps.Clone(d),
	}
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

// Intersect — пересечение словаря со всеми maps по ключам: в результат попадают пары d, ключи
// которых встречаются в каждом из maps, со значениями словаря-получателя.
//
// Значения не сравниваются: any может держать несравнимый динамический тип (срез, карту,
// функцию), а сравнение такого по == паникует. Возвращается новая карта, исходные не
// изменяются; без аргументов возвращается копия d. Сложность — O(Len() * len(maps)), каждое
// maps используется как готовое множество ключей.
func (d *dict[T]) Intersect(maps ...map[T]any) map[T]any {
	result := make(map[T]any, len(d.d))
	for key, value := range d.d {
		inAll := true
		for _, another := range maps {
			if _, ok := another[key]; !ok {
				inAll = false
				break
			}
		}
		if inAll {
			result[key] = value
		}
	}
	return result
}
