package balancer

import (
	"fmt"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// Balancer selects backends from a pool.
type Balancer interface {
	// Next returns the next eligible backend, or nil if none is available.
	Next() *backend.Backend

	// Algorithm returns the type of algorithm being used.
	Algorithm() Algorithm

	// Clone returns an independent balancer and the cloned pool it uses.
	Clone() (Balancer, *backend.Pool)
}

// Algorithm identifies a backend selection policy.
type Algorithm string

const (
	// AlgoRoundRobin cycles through online backends in pool order.
	AlgoRoundRobin Algorithm = "round_robin"

	// AlgoRoundRobinWeighted uses smooth weighted round robin.
	AlgoRoundRobinWeighted Algorithm = "round_robin_weighted"

	// AlgoLeastConnections selects the backend with the fewest in-flight requests.
	AlgoLeastConnections Algorithm = "least_connections"

	// AlgoLeastConnectionsWeighted compares in-flight requests divided by weight.
	AlgoLeastConnectionsWeighted Algorithm = "least_connections_weighted"

	// AlgoRandom selects uniformly from online backends.
	AlgoRandom Algorithm = "random"
)

// NewBalancer creates a balancer for the named algorithm.
func NewBalancer(algorithm Algorithm, pool *backend.Pool) (Balancer, error) {
	switch algorithm {
	case AlgoRoundRobin:
		return newRoundRobin(pool, false), nil
	case AlgoRoundRobinWeighted:
		return newRoundRobin(pool, true), nil
	case AlgoLeastConnections:
		return newLeastConnections(pool, false), nil
	case AlgoLeastConnectionsWeighted:
		return newLeastConnections(pool, true), nil
	case AlgoRandom:
		return newRandom(pool), nil
	default:
		return nil, fmt.Errorf("unknown algorithm: %q", algorithm)
	}
}

func isOnline(be *backend.Backend) bool {
	return be != nil && be.State() == backend.StateOnline
}
