package gateway

import (
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/health"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
	"github.com/Opxourc/gopher-proxy/internal/upstream"
)

// Gateway routes requests by hostname to registered upstreams.
// A Gateway must not be copied after first use.
type Gateway struct {
	proxy     *proxy.ReverseProxy
	routes    map[string]string // Immutable after construction.
	mu        sync.RWMutex
	upstreams map[string]upstream.Upstream
}

// NewGateway copies the validated hostname routes and creates a shared reverse proxy.
// Register the upstreams before serving requests.
func NewGateway(transport http.RoundTripper, routes map[string]string) Gateway {
	hosts := make(map[string]string, len(routes))

	for host, name := range routes {
		hosts[hostnameKey(host)] = upstreamKey(name)
	}

	return Gateway{
		proxy:  proxy.NewReverseProxy(transport),
		routes: hosts,
	}
}

// ServeHTTP matches the request host and looks up the live upstream.
// This is the entry point for all requests coming into the proxy.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host := r.Host

	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}

	name, ok := g.routes[hostnameKey(host)]
	if !ok {
		http.NotFound(w, r)
		return
	}

	g.mu.RLock()
	lb := g.upstreams[name].Balancer
	g.mu.RUnlock()

	g.proxy.Forward(w, r, lb)
}

// Register adds an upstream by name.
// Names are case-insensitive and leading and trailing whitespace is ignored.
// Duplicate names return an error.
func (g *Gateway) Register(name string, lb balancer.Balancer, pro *health.Prober, pool *backend.Pool) error {
	name = upstreamKey(name)
	if name == "" {
		return errors.New("upstream name is required")
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.upstreams[name]; exists {
		return fmt.Errorf("upstream %q is already registered", name)
	}

	u, err := upstream.New(name, lb, pro, pool)
	if err != nil {
		return err
	}

	if g.upstreams == nil {
		g.upstreams = make(map[string]upstream.Upstream)
	}

	g.upstreams[name] = u
	return nil
}

// Unregister removes the named upstream and cancels its health probes.
func (g *Gateway) Unregister(n string) bool {
	n = upstreamKey(n)

	g.mu.Lock()
	defer g.mu.Unlock()

	up, ok := g.upstreams[n]
	if !ok {
		return false
	}

	delete(g.upstreams, n)
	up.StopProbing()
	return true
}

// Upstreams returns inspection snapshots keyed by normalized name.
func (g *Gateway) Upstreams() map[string]upstream.Upstream {
	g.mu.RLock()
	ups := maps.Clone(g.upstreams)
	g.mu.RUnlock()

	if ups == nil {
		return make(map[string]upstream.Upstream)
	}

	for n, up := range ups {
		ups[n] = up.Snapshot()
	}

	return ups
}

// Get returns an inspection snapshot of the named upstream, or nil if absent.
func (g *Gateway) Get(n string) (*upstream.Upstream, bool) {
	n = upstreamKey(n)

	g.mu.RLock()
	up, ok := g.upstreams[n]
	g.mu.RUnlock()

	if !ok {
		return nil, false
	}

	snapshot := up.Snapshot()
	return &snapshot, true
}

// Count returns the number of registered upstreams.
func (g *Gateway) Count() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.upstreams)
}

func upstreamKey(n string) string {
	return strings.ToLower(strings.TrimSpace(n))
}

func hostnameKey(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}
