package balancer

import (
	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// Balancer balances requests across a pool of health backends.
type Balancer interface {
	// NextBackend finds the next healthy backend that can be used.
	// If a backend cannot be found, nil will be returned instead.
	NextBackend() *backend.Backend
}
