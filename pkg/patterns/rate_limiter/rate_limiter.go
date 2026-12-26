package rate_limiter

import "time"

type RateLimiter struct {
	leakyBucket chan struct{}

	closeChan     chan struct{}
	closeDoneChan chan struct{}
}

func NewLeakyBucketLimiter(limit uint, period time.Duration) RateLimiter {
	limiter := RateLimiter{
		leakyBucket:   make(chan struct{}, limit),
		closeChan:     make(chan struct{}),
		closeDoneChan: make(chan struct{}),
	}

	leakinterval := period.Nanoseconds() / int64(limit)
	go limiter.startPeriodicLeak(time.Duration(leakinterval))
	return limiter
}

func (l *RateLimiter) startPeriodicLeak(interval time.Duration) {
	timer := time.NewTicker(interval)
	defer func() {
		timer.Stop()
		close(l.closeChan)
	}()

	for {
		select {
		case <-l.closeChan:
			return
		default:
		}

		select {
		case <-l.closeChan:
			return
		case <-timer.C:
			select {
			case <-l.leakyBucket:
			default:
			}
		}
	}
}

func (l *RateLimiter) Allow() bool {
	select {
	case l.leakyBucket <- struct{}{}:
		return true
	default:
		return false
	}
}

func (l *RateLimiter) Shutdown() {
	close(l.closeChan)
	<-l.closeDoneChan
}

func main() {

}
