// Package timeout provides dynamic request deadline calculation using Jacobson's
// round-trip time estimation algorithm (RFC 6298).
package timeout

import (
	"math"
	"sync"
	"time"
)

// Tracker dynamically computes request timeouts based on observed network latencies.
type Tracker struct {
	mu sync.RWMutex

	minTimeout time.Duration
	maxTimeout time.Duration
	alpha      float64
	beta       float64
	k          float64

	initialized bool
	smoothedRTT time.Duration
	rttVar      time.Duration
}

// New creates a new Tracker with default RFC 6298 parameters.
func New() *Tracker {
	return &Tracker{
		minTimeout: 200 * time.Millisecond,
		maxTimeout: 1500 * time.Millisecond,
		alpha:      0.125,
		beta:       0.25,
		k:          4.0,
	}
}

// Update records a new latency sample and updates SRTT and RTTVAR calculations.
func (tr *Tracker) Update(rttSample time.Duration) {
	if rttSample <= 0 {
		return
	}

	tr.mu.Lock()
	defer tr.mu.Unlock()

	if !tr.initialized {
		tr.smoothedRTT = rttSample
		tr.rttVar = rttSample / 2
		tr.initialized = true
		return
	}

	// diff = |SRTT - RTT_sample|
	diff := math.Abs(float64(tr.smoothedRTT - rttSample))
	// RTTVAR = (1 - beta) * RTTVAR + beta * diff
	tr.rttVar = time.Duration((1-tr.beta)*float64(tr.rttVar) + tr.beta*float64(diff))
	// SRTT = (1 - alpha) * SRTT + alpha * RTT_sample
	tr.smoothedRTT = time.Duration((1-tr.alpha)*float64(tr.smoothedRTT) + tr.alpha*float64(rttSample))
}

// Timeout returns the current dynamic deadline duration clamped to configured boundaries.
func (tr *Tracker) Timeout() time.Duration {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	if !tr.initialized {
		return tr.maxTimeout
	}

	// timeout = SRTT + K * RTTVAR
	timeout := time.Duration(float64(tr.smoothedRTT) + tr.k*float64(tr.rttVar))
	return min(max(tr.minTimeout, timeout), tr.maxTimeout)
}

// SmoothedRTT returns the current SRTT.
func (tr *Tracker) SmoothedRTT() time.Duration {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return tr.smoothedRTT
}

// RTTVar returns the current RTTVAR.
func (tr *Tracker) RTTVar() time.Duration {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return tr.rttVar
}
