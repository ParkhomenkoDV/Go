package adapter_test

import (
	"context"
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/adapter"
)

// legacyClient — устаревший клиент без context.
type legacyClient struct{}

func (legacyClient) Fetch(id string) (string, error) {
	return "данные " + id, nil
}

// contextClient — клиент с context.
type contextClient struct{}

func (contextClient) Fetch(_ context.Context, id string) (string, error) {
	return "контекстные данные " + id, nil
}

func Example() {
	// новый код работает с интерфейсом с context,
	// а внутри скрывается старый клиент
	client := adapter.FromLegacy(legacyClient{})

	value, err := client.Fetch(context.Background(), "id-1")

	fmt.Println(value, err)
	// Output: данные id-1 <nil>
}

func ExampleToLegacy() {
	// обратное преобразование: context теряется
	legacy := adapter.ToLegacy(contextClient{})

	value, err := legacy.Fetch("id-2")

	fmt.Println(value, err)
	// Output: контекстные данные id-2 <nil>
}
