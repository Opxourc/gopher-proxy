package proxy

import (
	"net/http"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

// Handler can handle client requests through some algrorithm.
type Handler struct {
	Balancer balancer.Balancer
}

// ServeHTTP implements the http.Handler interface.
// It uses the balancer to find the next healthy backend and forwards the request to it.
// When there's no healthy backend available, it will return a 503 Service Unavailable response to the client.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	backend := h.Balancer.NextBackend()
	if backend == nil {
		http.Error(w, "No backends available", http.StatusServiceUnavailable)
		return
	}

	backend.IncrementRequests()
	defer backend.DecrementRequests()

	backend.ReverseProxy.ServeHTTP(w, r)
}
