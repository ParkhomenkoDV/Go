package options_test

import (
	"fmt"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/options"
)

func Example() {
	// настройки передаются именованными опциями, порядок не важен
	opts := options.New(
		options.WithName("сервис"),
		options.WithTimeout(5*time.Second),
		options.WithVerbose(),
	)

	fmt.Println(opts.Name, opts.Timeout, opts.Verbose)
	// Output: сервис 5s true
}

func ExampleNew_defaults() {
	// без опций остаются значения по умолчанию
	opts := options.New()

	fmt.Printf("%q %v %v\n", opts.Name, opts.Timeout, opts.Verbose)
	// Output: "" 0s false
}
