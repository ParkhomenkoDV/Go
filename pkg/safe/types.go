package safe

// number - числовые типы, для которых осмысленны сравнение с нулем и оператор /.
type number interface {
	~float32 | ~float64 |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// hashable - хэшируемые типы.
type hashable interface {
	~string | ~bool | number
}
