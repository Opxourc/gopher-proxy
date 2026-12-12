package balancer

import (
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// RoundRobin uses an algorithm that will evenly distribute requests among backends
// with weights to allow certain backends to be prioritized more or less.
type RoundRobin struct {
	pool *backend.BackendPool
	mu   sync.Mutex
}

// NewRoundRobin creates a new RoundRobin balancer with the given backend pool.
func NewRoundRobin(pool *backend.BackendPool) *RoundRobin {
	return &RoundRobin{
		pool: pool,
		mu:   sync.Mutex{},
	}
}

func (rr *RoundRobin) NextBackend() *backend.Backend {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	var (
		selected    *backend.Backend
		totalWeight int
	)

	for _, be := range rr.pool.Backends {
		if !be.IsAlive() || be.Weight <= 0 {
			continue
		}

		totalWeight += be.Weight
		be.CurrentWeight += be.Weight

		if selected == nil || be.CurrentWeight > selected.CurrentWeight {
			selected = be
		}
	}

	if selected != nil {
		selected.CurrentWeight -= totalWeight
	}

	return selected
}
