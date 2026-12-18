package backend

import (
	"net/url"
	"sync"
	"sync/atomic"
	"uuid"
)

// State represents the current availability of a backend.
type State string

const (
	// StateOnline indicates that a backend can accept requests.
	StateOnline State = "online"

	// StateOffline indicates that a backend cannot accept requests.
	StateOffline State = "offline"
)

// Backend represents a server that handles forwarded requests.
// ID, URL (including the value it points to),
// and Weight must not change once the backend is shared.
//
// A Backend must not be copied after first use.
type Backend struct {
	ID     uuid.UUID
	URL    *url.URL
	Weight int

	stateMu  sync.Mutex
	state    State
	inflight atomic.Int64
	score    atomic.Int64
}

// clone copies the backend state and URL.
func (b *Backend) clone() *Backend {
	cloned := &Backend{
		ID:     b.ID,
		Weight: b.Weight,
		state:  b.State(),
	}
	// score doesn't have a getter method since it doesn't need to be accessed from outside callers.
	cloned.inflight.Store(b.Inflight())
	cloned.score.Store(b.score.Load())

	if b.URL != nil {
		// url.Userinfo is immutable, so the URL value is all we need to copy.
		target := *b.URL
		cloned.URL = &target
	}

	return cloned
}

// NewBackend creates a backend that represents a server.
// Weight should be greater than 0 for algorithms that use weighted backend's by the load balancer.
// If the weight less than or equal to 0, then the backend will not be used by that algorithm.
func NewBackend(rawURL string, weight int) (*Backend, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	return &Backend{
		ID:     uuid.New(),
		URL:    target,
		Weight: weight,
		state:  StateOnline,
	}, nil
}

// State returns the backend's availability.
// The zero value is offline.
func (b *Backend) State() State {
	b.stateMu.Lock()
	defer b.stateMu.Unlock()

	if b.state == "" {
		return StateOffline
	}

	return b.state
}

// SetState updates the backend's availability.
func (b *Backend) SetState(state State) {
	b.stateMu.Lock()
	b.state = state
	b.stateMu.Unlock()
}

// IncInFlight increases the number of inflights by 1.
func (b *Backend) IncInFlight() {
	b.inflight.Add(1)
}

// DecInFlight decreases the number of inflights by 1.
// This value will not fall below 0.
func (b *Backend) DecInFlight() {
	for count := b.inflight.Load(); count > 0; count = b.inflight.Load() {
		if b.inflight.CompareAndSwap(count, count-1) {
			return
		}
	}
}

// Inflight returns the number of active requests for this backend.
func (b *Backend) Inflight() int64 {
	return b.inflight.Load()
}

// AddScore adjusts the backend's dynamic balancing score and returns the new score.
func (b *Backend) AddScore(delta int) int64 {
	return b.score.Add(int64(delta))
}
