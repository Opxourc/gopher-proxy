package health

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

// HealthChecker can check the health of Backend's in it's Pool reference.
type HealthChecker struct {
	Pool     *backend.BackendPool
	Interval time.Duration
	Path     string
	Client   *http.Client
}

// CheckBackend checks a specific Backend on whether it's alive or not.
// The Backend will have it's state updated based on this check.
func (hc *HealthChecker) CheckBackend(be *backend.Backend) {
	// The proxy shouldn't assume what health endpoint routing may be
	// Use a environment variable to dynamically update the routing
	route := hc.Path
	if route == "" {
		route = os.Getenv("HEALTH_ROUTE")
	}
	if route == "" {
		log.Println("HEALTH_ROUTE environment variable is undefined and was defaulted to '/health'")
		route = "/api"
	}

	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodHead,
		be.URL.ResolveReference(&url.URL{Path: route}).String(), nil,
	)
	if err != nil {
		be.SetAlive(false)
		return
	}

	resp, err := hc.Client.Do(req)
	if err != nil {
		be.SetAlive(false)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		be.SetAlive(false)
		return
	}
	be.SetAlive(true)
}

// CheckAll checks on all Backend's in the Pool to see if they're alive or not.
func (hc *HealthChecker) CheckAll() {
	for _, be := range hc.Pool.Backends {
		hc.CheckBackend(be)
	}
}

// Start creates an forever loop that will constantly check the health of backends
// This should be ran in a seperate gorountine so it's non-blocking.
func (hc *HealthChecker) Start() {
	ticker := time.NewTicker(hc.Interval)
	defer ticker.Stop()

	hc.CheckAll()
	for {
		<-ticker.C
		hc.CheckAll()
	}
}
