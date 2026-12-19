package balancer

import (
	"slices"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

type roundRobin struct {
	mu       sync.Mutex
	pool     *backend.Pool
	weighted bool
	next     int
}

func newRoundRobin(pool *backend.Pool, weighted bool) *roundRobin {
	return &roundRobin{pool: pool, weighted: weighted}
}

func (rr *roundRobin) Algorithm() Algorithm {
	if rr.weighted {
		return AlgoRoundRobinWeighted
	}

	return AlgoRoundRobin
}

func (rr *roundRobin) Clone() (Balancer, *backend.Pool) {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	pool := rr.pool.Clone()

	return &roundRobin{
		pool:     pool,
		weighted: rr.weighted,
		next:     rr.next,
	}, pool
}

func (rr *roundRobin) Next() *backend.Backend {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	backends := rr.pool.Backends()

	if !rr.weighted {
		return rr.nextUnweighted(backends)
	}

	candidates := slices.DeleteFunc(backends, func(be *backend.Backend) bool {
		return !isOnline(be) || be.Weight <= 0
	})

	return pickSmoothWeighted(candidates)
}

func (rr *roundRobin) nextUnweighted(members []*backend.Backend) *backend.Backend {
	for offset := range len(members) {
		index := (rr.next + offset) % len(members)

		if be := members[index]; isOnline(be) {
			rr.next = (index + 1) % len(members)
			return be
		}
	}

	return nil
}

// pickSmoothWeighted picks from eligible backends in pool order.
// The caller serializes selection and cloning so score updates stay together.
func pickSmoothWeighted(candidates []*backend.Backend) *backend.Backend {
	var (
		selected    *backend.Backend
		bestScore   int64
		totalWeight int
	)

	for _, be := range candidates {
		totalWeight += be.Weight
		score := be.AddScore(be.Weight)

		if selected == nil || score > bestScore {
			selected = be
			bestScore = score
		}
	}

	if selected != nil {
		selected.AddScore(-totalWeight)
	}

	return selected
}
