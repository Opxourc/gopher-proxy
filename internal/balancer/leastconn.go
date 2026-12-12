package balancer

import (
	"math"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// LeastConnections uses an algorithm that will select backends that have the least
// amount of active requests with weights to prioritize certain backends more or less.
type LeastConnections struct {
	pool *backend.BackendPool
	mu   sync.Mutex
}

// NewLeastConnections creates a new LeastConnections balancer with the given backend pool.
func NewLeastConnections(pool *backend.BackendPool) *LeastConnections {
	return &LeastConnections{
		pool: pool,
		mu:   sync.Mutex{},
	}
}

func (lc *LeastConnections) NextBackend() *backend.Backend {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	var candidates []*backend.Backend
	minLoad := math.Inf(1)

	// Find backends with the lowests weighted load.
	for _, be := range lc.pool.Backends {
		if !be.IsAlive() || be.Weight <= 0 {
			continue
		}

		load := float64(be.GetActiveRequests()) / float64(be.Weight)

		if load < minLoad {
			minLoad = load
			candidates = candidates[:0]
		}

		if load == minLoad {
			candidates = append(candidates, be)
		}
	}

	// No healthy backends.
	if len(candidates) == 0 {
		return nil
	}

	// No tie.
	if len(candidates) == 1 {
		return candidates[0]
	}

	return breakTie(candidates)
}

func breakTie(candidates []*backend.Backend) *backend.Backend {
	var selected *backend.Backend
	totalWeight := 0

	for _, be := range candidates {
		totalWeight += be.Weight
		be.CurrentWeight += be.Weight

		if selected == nil || be.CurrentWeight > selected.CurrentWeight {
			selected = be
		}
	}

	selected.CurrentWeight -= totalWeight
	return selected
}
