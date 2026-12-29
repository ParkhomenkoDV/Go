package safe

import "errors"

// ZeroDeviesion — знаменатель равен нулю и деление не определено.
var ZeroDeviesion = errors.New("zeroDeviesion")

// Div — безопасное деление: вместо паники при нулевом знаменателе возвращает ноль T и
// ZeroDeviesion.
func Div[T number](numerator, denumerator T) (T, error) {
	if denumerator == 0 {
		return 0, ZeroDeviesion
	}
	return numerator / denumerator, nil
}
