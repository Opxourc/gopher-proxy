package balancer

import (
	"fmt"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// Balancer ensures that requests are distributed in a specific way
// that works well with the pool of backend(s).
type Balancer interface {
	// NextBackend uses an algorithm to find the next healthy backend.
	NextBackend() *backend.Backend
}

const (
	AlgoRoundRobin       string = "round_robin"
	AlgoLeastConnections string = "least_connections"
)

// NewBalancer creates a balancer based on the algorithm and pool provided.
// If the algorithm isn't recogonized, an error will be returned.
func NewBalancer(algo string, pool *backend.BackendPool) (Balancer, error) {
	switch algo {
	case AlgoRoundRobin, "red_robin":
		return NewRoundRobin(pool), nil
	case AlgoLeastConnections:
		return NewLeastConnections(pool), nil
	default:
		return nil, fmt.Errorf("unknown algorithm: %s", algo)
	}
}
