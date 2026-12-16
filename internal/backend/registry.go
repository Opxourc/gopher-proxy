package backend

import (
	"maps"
	"sync"
)

// Registry holds backend pools by name.
// Its zero value is ready to use.
type Registry struct {
	mu    sync.RWMutex
	pools map[string]*Pool
}

// NewRegistry creates an empty registry.
func NewRegistry() *Registry {
	return &Registry{}
}

// Add registers pool under name.
// It returns false if the name is already in use or pool is nil.
func (r *Registry) Add(name string, pool *Pool) bool {
	if pool == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.pools[name]; exists {
		return false
	}
	if r.pools == nil {
		r.pools = make(map[string]*Pool)
	}
	r.pools[name] = pool

	return true
}

// Get returns the pool registered under name and whether it was found.
func (r *Registry) Get(name string) (*Pool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	pool, found := r.pools[name]
	return pool, found
}

// Delete removes the named pool and reports whether it was found.
func (r *Registry) Delete(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, found := r.pools[name]; !found {
		return false
	}
	delete(r.pools, name)

	return true
}

// Pools returns a snapshot of the registered names and their pools.
func (r *Registry) Pools() map[string]*Pool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return maps.Clone(r.pools)
}

// Count returns the number of registered pools.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.pools)
}
