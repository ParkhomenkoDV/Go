// Package semaphore реализует семафор на канале:
// не более nTickets горутин могут находиться в критической секции.
package semaphore

// Semaphore ограничения на число одновременных пользователей ресурса.
//
// Работает как счётчик слотов в канале:
// пока в канале есть свободный слот, новый пользователь проходит, иначе ждёт освобождения.
type Semaphore struct {
	tickets chan struct{}
}

// New создаёт Semaphore на nTickets одновременно занятых слотов.
//
// Значения по умолчанию не заводятся:
// при nTickets == 0 канал без ёмкости, и Acquire заблокируется навсегда.
func New(nTickets uint) Semaphore {
	return Semaphore{
		tickets: make(chan struct{}, nTickets),
	}
}

// Acquire занимает слот, блокируясь, если все слоты заняты.
//
// Каждый успешный Acquire обязан парным Release — иначе слоты закончатся и остальные горутины встанут навсегда.
func (s *Semaphore) Acquire() {
	s.tickets <- struct{}{}
}

// Release освобождает занятый слот, делая его доступным для ожидающего Acquire.
func (s *Semaphore) Release() {
	<-s.tickets
}
