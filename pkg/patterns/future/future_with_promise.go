package future

type FutureWithPromise[T any] struct {
	result <-chan T
}

func NewFutureWithPromise[T any](result <-chan T) FutureWithPromise[T] {
	return FutureWithPromise[T]{
		result: result,
	}
}

func (f *FutureWithPromise[T]) Get() T {
	return <-f.result
}

type Promise[T any] struct {
	result chan T
}

func NewPromise[T any]() Promise[T] {
	return Promise[T]{
		result: make(chan T),
	}
}

func (p *Promise[T]) Set(value T) {
	p.result <- value
	close(p.result)
}

func (p *Promise[T]) GetFuture() FutureWithPromise[T] {
	return NewFutureWithPromise(p.result)
}

/*
func main() {
	promise := NewPromise[string]()

	go func() {
		time.Sleep(1 * time.Second)
		promise.Set("agreement")
	}()

	future := promise.GetFuture() // будущее наступит тогда, когда обещание будет выполнено
	value := future.Get()
	fmt.Println(value)
}
*/
