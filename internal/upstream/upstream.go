package upstream

import (
	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

// Upstream groups a named service's backend pool and its balancer.
type Upstream struct {
	Name     string
	Pool     *backend.Pool
	Balancer balancer.Balancer
}
