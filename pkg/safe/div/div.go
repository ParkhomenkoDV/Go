package div

import (
	"errors"

	"github.com/ParkhomenkoDV/Go/pkg/safe/types"
)

// ZeroDiviesion — знаменатель равен нулю и деление не определено.
var ZeroDiviesion = errors.New("zeroDiviesion")

// Div — безопасное деление.
// Вместо паники при нулевом знаменателе возвращает ноль T и ZeroDeviesion.
func Div[T types.Number](numerator, denumerator T) (T, error) {
	if denumerator == 0 {
		return 0, ZeroDiviesion
	}
	return numerator / denumerator, nil
}
