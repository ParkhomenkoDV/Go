package types

// Number - числовые типы, для которых осмысленны сравнение с нулем и оператор /.
type Number interface {
	~float32 | ~float64 |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Hashable - хэшируемые типы.
type Hashable interface {
	~string | ~bool | Number
}
