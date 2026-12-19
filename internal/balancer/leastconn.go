package balancer

import (
	"math"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

type leastConnections struct {
	pool     *backend.Pool
	weighted bool
	mu       sync.Mutex
}

func newLeastConnections(pool *backend.Pool, weighted bool) *leastConnections {
	return &leastConnections{
		pool:     pool,
		weighted: weighted,
	}
}

func (lc *leastConnections) Algorithm() Algorithm {
	if lc.weighted {
		return AlgoLeastConnectionsWeighted
	}

	return AlgoLeastConnections
}

func (lc *leastConnections) Clone() (Balancer, *backend.Pool) {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	pool := lc.pool.Clone()

	return &leastConnections{
		pool:     pool,
		weighted: lc.weighted,
	}, pool
}

func (lc *leastConnections) Next() *backend.Backend {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	backends := lc.pool.Backends()

	if !lc.weighted {
		return pickLeastInflight(backends)
	}

	var candidates []*backend.Backend
	minLoad := math.Inf(1)

	// Find backends with the lowest weighted load.
	for _, be := range backends {
		if !isOnline(be) || be.Weight <= 0 {
			continue
		}

		load := float64(be.Inflight()) / float64(be.Weight)

		if load < minLoad {
			minLoad = load
			candidates = candidates[:0]
		}

		if load == minLoad {
			candidates = append(candidates, be)
		}
	}

	if len(candidates) == 1 {
		return candidates[0]
	}

	return pickSmoothWeighted(candidates)
}

func pickLeastInflight(backends []*backend.Backend) *backend.Backend {
	var (
		selected *backend.Backend
		least    int64
	)

	for _, be := range backends {
		if !isOnline(be) {
			continue
		}

		count := be.Inflight()
		if selected == nil || count < least {
			selected = be
			least = count
		}
	}

	return selected
}
