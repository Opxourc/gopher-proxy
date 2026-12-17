package upstream

import (
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

// Registry holds upstreams by name. Its zero value is ready to use.
type Registry struct {
	mu        sync.RWMutex
	upstreams map[string]Upstream
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Add registers a named pool and creates its balancer using the given algorithm.
func (r *Registry) Add(name, algo string, pool *backend.Pool) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("upstream name is required")
	}
	if pool == nil {
		return fmt.Errorf("upstream %q: pool is nil", name)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.upstreams[name]; exists {
		return fmt.Errorf("upstream %q is already registered", name)
	}

	lb, err := balancer.NewBalancer(algo, pool)
	if err != nil {
		return fmt.Errorf("upstream %q: %w", name, err)
	}

	if r.upstreams == nil {
		r.upstreams = make(map[string]Upstream)
	}

	r.upstreams[name] = Upstream{
		Name:     name,
		Pool:     pool,
		Balancer: lb,
	}

	return nil
}

// Get returns a copy of the named entry and whether it was found.
// Its pool and balancer are the live instances.
func (r *Registry) Get(name string) (Upstream, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	upstream, found := r.upstreams[name]
	return upstream, found
}

// Delete removes the named upstream and reports whether it was found.
func (r *Registry) Delete(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, found := r.upstreams[name]; !found {
		return false
	}
	delete(r.upstreams, name)

	return true
}

// Upstreams returns independent copies of the upstreams and their services.
func (r *Registry) Upstreams() map[string]Upstream {
	r.mu.RLock()
	entries := maps.Clone(r.upstreams)
	r.mu.RUnlock()

	for name, entry := range entries {
		clonedBalancer, clonedPool := entry.Balancer.Clone()
		entries[name] = Upstream{
			Name:     entry.Name,
			Pool:     clonedPool,
			Balancer: clonedBalancer,
		}
	}

	return entries
}

// Count returns the number of registered upstreams.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.upstreams)
}
