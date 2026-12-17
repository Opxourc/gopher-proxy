package gateway

import (
	"errors"
	"fmt"
	"maps"
	"net/http/httputil"
	"strings"
	"sync"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/health"
	"github.com/Opxourc/gopher-proxy/internal/upstream"
)

// Gateway manages the upstreams available at the proxy's entry point.
// A Gateway must not be copied after first use.
type Gateway struct {
	proxy     *httputil.ReverseProxy
	mu        sync.RWMutex
	upstreams map[string]upstream.Upstream
}

// NewGateway creates a gateway with no upstreams and the provided proxy.
func NewGateway(p *httputil.ReverseProxy) Gateway {
	return Gateway{proxy: p}
}

// Register adds an upstream by name. Names are case-insensitive and leading
// and trailing whitespace is ignored. Duplicate names return an error.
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
