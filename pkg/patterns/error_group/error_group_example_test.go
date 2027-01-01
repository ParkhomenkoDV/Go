package errorgroup_test

import (
	"errors"
	"fmt"

	errorgroup "github.com/ParkhomenkoDV/Go/pkg/patterns/error_group"
)

func Example() {
	group, done := errorgroup.New()

	// вторая задача висит на отмене; стартуем её первой, чтобы
	// первая гарантированно застала её работающей
	started := make(chan struct{})

	group.Go(func() error {
		close(started)

		<-done
		fmt.Println("canceled")

		return nil
	})

	<-started

	// первая задача завершается ошибкой — она закрывает done
	group.Go(func() error {
		return errors.New("boom")
	})

	err := group.Wait()

	fmt.Println("err:", err)
	// Output:
	// canceled
	// err: boom
}
