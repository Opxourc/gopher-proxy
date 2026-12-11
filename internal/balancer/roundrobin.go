package balancer

import (
	"sync/atomic"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// RoundRobin implements the balancer.Balancer interface using a round-robin algorithm.
type RoundRobin struct {
	Pool    *backend.BackendPool
	Current atomic.Uint64
}

// NewRoundRobin creates a new RoundRobin balancer with the given backend pool.
func NewRoundRobin(pool *backend.BackendPool) *RoundRobin {
	rr := &RoundRobin{
		Pool:    pool,
		Current: atomic.Uint64{},
	}
	rr.Current.Store(0)
	return rr
}

// NextBackend implements the balancer.Balancer interface.
// The algorithm is a simple round-robin that skips unhealthy backends.
func (rr *RoundRobin) NextBackend() *backend.Backend {
	length := len(rr.Pool.Backends)
	if length == 0 {
		return nil
	}

	healthyIndexes := make([]int, 0, length)
	for i, backend := range rr.Pool.Backends {
		if backend.IsAlive() {
			healthyIndexes = append(healthyIndexes, i)
		}
	}

	if len(healthyIndexes) == 0 {
		return nil
	}

	index := (rr.Current.Add(1) - 1) % uint64(len(healthyIndexes))
	return rr.Pool.Backends[healthyIndexes[index]]
}
