package backend

import (
	"net/http"
	"sync/atomic"
)

// BackendPool is a collection of Backends that can be used by the reverse proxy.
type BackendPool struct {
	Backends []*Backend

	// Current is the currently selected index in Backends,
	// acting as a round-robin selector for load balancing.
	//
	// Due to the lieklihood of concurrent access to this value,
	// it is an atomic value to ensure that the index is safe to use.
	Current atomic.Uint64
}

// AddBackend adds a Backend to the BackendPool.
func (bp *BackendPool) AddBackend(backend *Backend) {
	bp.Backends = append(bp.Backends, backend)
}

// NextBackend moves the Current value to the next avaliable index or 0 in Backends.
// If there's no elements in Backends, nil will be returned instead.
func (bp *BackendPool) NextBackend() *Backend {
	if len(bp.Backends) == 0 {
		return nil
	}

	index := (bp.Current.Add(1) - 1) % uint64(len(bp.Backends))
	return bp.Backends[index]
}

// ServeHTTP implements the http.Handler interface for BackendPool.
// It forwards the request to the next avaliable Backend in the pool.
//
// If there are no Backends in the pool,
// it will return a 503 Server Unavaliable response to the client.
func (bp *BackendPool) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend := bp.NextBackend()
	if backend == nil {
		http.Error(
			w, "No backends available",
			http.StatusServiceUnavailable,
		)
		return
	}

	backend.ReverseProxy.ServeHTTP(w, r)
}
