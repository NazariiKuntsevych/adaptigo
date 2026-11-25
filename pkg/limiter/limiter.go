// Package limiter implements a concurrency limiter to protect downstream
// services from overload and queue saturation.
package limiter

import (
	"errors"
	"sync"
)

// ErrLimitExceeded is returned when the number of concurrent in-flight requests
// reaches or exceeds the concurrency limit.
var ErrLimitExceeded = errors.New("concurrency limit exceeded")

// Limiter manages concurrency limits for outbound requests.
type Limiter struct {
	mu       sync.Mutex
	limit    float64
	inFlight int
}

// New creates a new Limiter with the specified concurrency limit.
func New(limit float64) *Limiter {
	if limit <= 0 {
		limit = 35.0
	}

	return &Limiter{
		limit: limit,
	}
}

// Acquire attempts to reserve an execution slot.
// On success, it returns an idempotent release function that must be called once the operation completes.
// If the current concurrency limit is exceeded, it returns ErrLimitExceeded.
func (l *Limiter) Acquire() (func(), error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if float64(l.inFlight) >= l.limit {
		return nil, ErrLimitExceeded
	}

	l.inFlight++

	var once sync.Once
	release := func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.inFlight--
		})
	}
	return release, nil
}

// Limit returns the current concurrency capacity.
func (l *Limiter) Limit() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.limit
}

// InFlight returns the number of active requests currently occupying execution slots.
func (l *Limiter) InFlight() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	return l.inFlight
}
