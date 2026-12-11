package balancer

import "github.com/Opxourc/gopher-proxy/internal/backend"

type LeastConnections struct {
	Pool *backend.BackendPool
}

// NextBackend implements the balancer.Balancer interface.
// A backend is picked based on it having the least amount of active requests.
func (lc *LeastConnections) NextBackend() *backend.Backend {
	var selected *backend.Backend = nil
	for _, backend := range lc.Pool.Backends {
		if !backend.IsAlive() {
			continue
		}
		if selected == nil {
			selected = backend
			continue
		}
		if backend.GetActiveRequests() < selected.GetActiveRequests() {
			selected = backend
		}
	}
	return selected
}
