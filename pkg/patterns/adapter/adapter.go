// Package adapter реализует перевод одного интерфейса в другой
//
// Адаптер нужен, когда есть готовый код с одним интерфейсом, а принимать надо другой:
// старый API не переписываем, а оборачиваем в совместимую оболочку.
//
// Классический пример — приведение «старой» функции, возвращающей (значение, ошибка), к «новой» сигнатуре с context.
package adapter

import "context"

// Legacy — устаревший интерфейс без context.
type Legacy interface {
	Fetch(id string) (string, error)
}

// Contextual — текущий интерфейс с context.
type Contextual interface {
	Fetch(ctx context.Context, id string) (string, error)
}

// FromLegacy оборачивает Legacy в Contextual.
//
// ctx в адаптере не используется: у исходного интерфейса его нет.
// Если старый код должен уважать отмену, оборачивайте его в
// собственный адаптер, читающий ctx.
func FromLegacy(legacy Legacy) Contextual {
	return legacyAdapter{legacy: legacy}
}

type legacyAdapter struct {
	legacy Legacy
}

func (a legacyAdapter) Fetch(_ context.Context, id string) (string, error) {
	return a.legacy.Fetch(id)
}

// ToLegacy разворачивает Contextual обратно в Legacy.
//
// ctx теряется: вызывающий Legacy-кода не может повлиять на отмену.
func ToLegacy(ctx Contextual) Legacy {
	return contextualAdapter{ctx: ctx}
}

type contextualAdapter struct {
	ctx Contextual
}

func (a contextualAdapter) Fetch(id string) (string, error) {
	return a.ctx.Fetch(context.Background(), id)
}
