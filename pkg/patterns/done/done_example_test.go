package done_test

import (
	"fmt"

	"github.com/ParkhomenkoDV/Go/pkg/patterns/done"
)

func Example() {
	doneCh := make(chan struct{})

	// work вызывается на каждой итерации, пока done не закрыт
	result := done.Process(doneCh, func() {})

	close(doneCh)
	<-result // ждём, пока горутина увидит отмену и завершится

	fmt.Println("terminated")
	// Output: terminated
}
