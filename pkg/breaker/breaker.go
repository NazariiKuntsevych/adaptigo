// Package breaker implements a three-state circuit breaker to protect
// downstream services from cascading failures.
package breaker

import (
	"errors"
	"sync"
	"time"
)

// ErrCircuitOpen indicates that the circuit is currently open.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// State represents the operational state of the circuit breaker.
type State int

const (
	// StateClosed allows requests through and monitors failures.
	StateClosed State = iota

	// StateHalfOpen permits a trial request to test downstream recovery.
	StateHalfOpen

	// StateOpen sheds incoming traffic fast without reaching the network.
	StateOpen
)

// String returns the human-readable representation of the circuit state.
func (s State) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateHalfOpen:
		return "HALF-OPEN"
	case StateOpen:
		return "OPEN"
	default:
		return "UNKNOWN"
	}
}

// Breaker coordinates state transitions and request admission based on downstream health.
type Breaker struct {
	mu    sync.Mutex
	state State

	failureThreshold int
	cooldown         time.Duration

	failures        int
	openUntil       time.Time
	lastStateChange time.Time
}

// New creates a new Breaker with the given consecutive failure threshold and cooldown duration.
func New(failureThreshold int, cooldown time.Duration) *Breaker {
	if failureThreshold <= 0 {
		failureThreshold = 5
	}
	if cooldown <= 0 {
		cooldown = 5 * time.Second
	}

	return &Breaker{
		state:            StateClosed,
		failureThreshold: failureThreshold,
		cooldown:         cooldown,
		lastStateChange:  time.Now(),
	}
}

// Allow determines if an outbound request should proceed.
// Returns nil if allowed, or ErrCircuitOpen if rejected.
func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if b.state == StateOpen && now.After(b.openUntil) {
		b.toHalfOpen(now)
	}

	switch b.state {
	case StateClosed, StateHalfOpen:
		return nil

	case StateOpen:
		return ErrCircuitOpen

	default:
		return ErrCircuitOpen
	}
}

// Update records the invocation outcome and transitions breaker state if thresholds are met.
func (b *Breaker) Update(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	switch b.state {
	case StateClosed:
		if !success {
			b.failures++
			if b.failures >= b.failureThreshold {
				b.toOpen(now)
			}
		} else {
			b.failures = 0
		}

	case StateHalfOpen:
		if !success {
			b.toOpen(now)
		} else {
			b.toClosed(now)
		}
	}
}

// State returns the current operational state, evaluating cooldown transitions if applicable.
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	if b.state == StateOpen && now.After(b.openUntil) {
		b.toHalfOpen(now)
	}
	return b.state
}

// toClosed transitions the circuit to the CLOSED state and resets failure counters.
func (b *Breaker) toClosed(now time.Time) {
	b.state = StateClosed
	b.lastStateChange = now
	b.failures = 0
}

// toHalfOpen transitions the circuit to the HALF-OPEN state to test downstream recovery.
func (b *Breaker) toHalfOpen(now time.Time) {
	b.state = StateHalfOpen
	b.lastStateChange = now
}

// toOpen transitions the circuit to the OPEN state and sets the cooldown deadline.
func (b *Breaker) toOpen(now time.Time) {
	b.state = StateOpen
	b.lastStateChange = now
	b.failures = 0
	b.openUntil = now.Add(b.cooldown)
}
