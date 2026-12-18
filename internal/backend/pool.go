package backend

import (
	"slices"
	"sync"
	"uuid"
)

// Pool holds an ordered collection of backends.
// Its zero value is ready to use.
type Pool struct {
	backends []*Backend
	mu       sync.RWMutex
}

// NewPool creates a pool with the given backends.
func NewPool(b *[]*Backend) *Pool {
	return &Pool{
		backends: slices.Clone(*b),
		mu:       sync.RWMutex{},
	}
}

// Clone copies the pool and its backends. Callers must serialize it with
// balancers that update the backends' current weights.
func (bp *Pool) Clone() *Pool {
	members := bp.Backends()
	for i, member := range members {
		if member != nil {
			members[i] = member.clone()
		}
	}
	return &Pool{backends: members}
}

// Add appends a Backend to the BackendPool.
func (bp *Pool) Add(be *Backend) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	bp.backends = append(bp.backends, be)
}

// Delete removes the first backend with the given ID and reports whether it was found.
func (bp *Pool) Delete(id uuid.UUID) bool {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	for i, be := range bp.backends {
		if be != nil && be.ID == id {
			bp.backends = slices.Delete(bp.backends, i, i+1)
			return true
		}
	}

	return false
}

// Backends returns a snapshot of pool membership, not copies of the backends.
func (bp *Pool) Backends() []*Backend {
	bp.mu.RLock()
	defer bp.mu.RUnlock()

	return slices.Clone(bp.backends)
}

// Count returns the number of backends in the pool.
func (bp *Pool) Count() int {
	bp.mu.RLock()
	defer bp.mu.RUnlock()

	return len(bp.backends)
}
