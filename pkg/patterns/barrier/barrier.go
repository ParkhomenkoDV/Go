// Package barrier реализует синхронизацию группы горутин:
// Before ждет, пока все участники дойдут до этой точки.
// After ждет, пока все участники завершат предыдущий этап работы.
package barrier

import (
	"sync"
)

// Barrier - двухфазный барьер для size участников.
//
// Один проход состоит из двух точек:
// - Before - "все дошли до начала этапа",
// - After - "все закончили этап".
// Barrier не сбрасывается сам:
// для следующего раунда каждый участник снова проходит обе фазы,
// и счетчики возвращаются в исходное состояние.
type Barrier struct {
	before chan struct{}
	after  chan struct{}
	count  uint
	size   uint
	mutex  sync.Mutex
}

// New создает Barrier на size участников.
//
// Каналы емкостью size:
// это позволяет писать в них под мьютексом, не блокируясь.
// При size == 0 барьер проходит мгновенно.
func New(size uint) *Barrier {
	return &Barrier{
		size:   size,
		before: make(chan struct{}, size),
		after:  make(chan struct{}, size),
	}
}

// Before блокирует вызывающего, пока все size участников не вызовут Before.
//
// Последний пришедший, увеличивший счетчик до size,
// пишет все size сигналов сразу (канал на это емкий) и разблокирует остальных чтением.
func (b *Barrier) Before() {
	b.mutex.Lock()

	b.count++
	if b.count == b.size { // если заполнили нужное количество задач
		for i := 0; i < int(b.size); i++ {
			b.before <- struct{}{} // пишем все вместе
		}
	}

	b.mutex.Unlock()
	<-b.before // Либо Lock, либо читка после записи всех вместе
}

// After блокирует вызывающего, пока все size участников не вызовут After.
//
// Зеркально Before, но счетчик убывает:
// последний ушедший открывает следующую фазу для всех.
func (b *Barrier) After() {
	b.mutex.Lock()

	b.count--
	if b.count == 0 {
		for i := 0; i < int(b.size); i++ {
			b.after <- struct{}{}
		}
	}

	b.mutex.Unlock()
	<-b.after
}
