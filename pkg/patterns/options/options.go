// Package options реализует паттерн «функциональные опции» — идиоматичный способ конструировать структуры с большим числом настраиваемых полей.
//
// Вместо конструктора с десятком аргументов (порядок которых легко перепутать) или публичной структуры со всеми полями наружу, вызывающий передаёт только те настройки, которые ему нужны:
//
//	cli := New(WithName("app"), WithTimeout(time.Second))
//
// Преимущества: порядок аргументов не важен, каждое поле настраивается по имени, а новые опции добавляются без слома старых вызовов.
package options

import "time"

// Options — накопленные настройки.
//
// Создаётся через NewOptions;
// вызывающий код его не видит — работает только через опции.
type Options struct {
	Name    string
	Timeout time.Duration
	Retries int
	Verbose bool
}

// Option — функция, применяющая одну настройку к Options.
type Option func(*Options)

// New собирает Options из списка опций.
//
// Значения по умолчанию: пустое имя, нулевой таймаут, ноль попыток, выключенный режим подробностей.
// Опции применяются по порядку, поэтому последняя выигрывает.
func New(opts ...Option) Options {
	result := Options{}

	for _, opt := range opts {
		opt(&result)
	}

	return result
}

// WithName задаёт имя.
func WithName(name string) Option {
	return func(o *Options) { o.Name = name }
}

// WithTimeout задаёт таймаут операции.
func WithTimeout(d time.Duration) Option {
	return func(o *Options) { o.Timeout = d }
}

// WithRetries задаёт число повторных попыток.
func WithRetries(n int) Option {
	return func(o *Options) { o.Retries = n }
}

// WithVerbose включает режим подробностей.
func WithVerbose() Option {
	return func(o *Options) { o.Verbose = true }
}
