// Package errorgroup реализует группу горутин с отменой:
// первая задача, вернувшая ошибку, отменяет все остальные через общий канал done.
//
// Отличие от WaitGroup: группа умеет останавливаться по первой ошибке.
// Остальные задачи получают сигнал отмены и могут выйти из работы раньше, а Wait возвращает причину остановки.
package errorgroup

import "sync"

// ErrorGroup — группа задач с отменой по первой ошибке.
type ErrorGroup struct {
	mu   sync.Mutex
	err  error
	done chan struct{}
	wg   sync.WaitGroup
	once sync.Once
}

// New создаёт ErrorGroup и канал отмены.
//
// Канал отмены удобно передавать задачам, которые сами умеют его слушать:
// он закрывается, когда какая-то задача вернула ошибку.
func New() (*ErrorGroup, chan struct{}) {
	done := make(chan struct{})

	return &ErrorGroup{
		done: done,
	}, done
}

// Go запускает задачу.
//
// Если отмена уже пришла до старта, задача не выполняется вовсе.
// При ошибке группы закрывает канал done, сигнализируя остальным задачам об отмене;
// первой ошибкой становится первая по времени.
func (eg *ErrorGroup) Go(task func() error) {
	eg.wg.Go(func() {
		select {
		case <-eg.done:
			return
		default:
			if err := task(); err != nil {
				eg.once.Do(func() {
					eg.mu.Lock()
					eg.err = err
					eg.mu.Unlock()

					close(eg.done)
				})
			}
		}
	})
}

// Wait ждёт завершения всех запущенных задач и возвращает первую ошибку (или nil).
//
// Ошибку отдельной задачи Wait не собирает — возвращается только та, из-за которой группа остановилась.
func (eg *ErrorGroup) Wait() error {
	eg.wg.Wait()

	eg.mu.Lock()
	defer eg.mu.Unlock()

	return eg.err
}
