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
func NewPool(backends []*Backend) *Pool {
	return &Pool{backends: slices.Clone(backends)}
}

// Clone copies the pool and its backends.
// To capture scores from the same selection cycle,
// clone through the balancer, which locks around selection.
func (p *Pool) Clone() *Pool {
	backends := p.Backends()

	for i, be := range backends {
		if be != nil {
			backends[i] = be.clone()
		}
	}

	return &Pool{backends: backends}
}

// Add appends a Backend to the BackendPool.
func (p *Pool) Add(be *Backend) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.backends = append(p.backends, be)
}

// Delete removes the first backend with the given ID and reports whether it was found.
func (p *Pool) Delete(id uuid.UUID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, be := range p.backends {
		if be != nil && be.ID == id {
			p.backends = slices.Delete(p.backends, i, i+1)
			return true
		}
	}

	return false
}

// Backends returns a snapshot of pool membership, not copies of the backends.
func (p *Pool) Backends() []*Backend {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return slices.Clone(p.backends)
}

// Count returns the number of backends in the pool.
func (p *Pool) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return len(p.backends)
}
