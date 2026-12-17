package upstream

import (
	"context"
	"fmt"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/health"
)

// Upstream groups the services used to select and monitor backends for a name.
type Upstream struct {
	Name     string
	Pool     *backend.Pool
	Prober   *health.Prober
	Balancer balancer.Balancer

	cancelProbe context.CancelFunc
}

// New creates an upstream and starts its prober if enabled. Supply a balancer
// for pool and a dedicated prober initialized by health.NewProber, or nil.
func New(name string, lb balancer.Balancer, pro *health.Prober, pool *backend.Pool) (Upstream, error) {
	if pool == nil {
		return Upstream{}, fmt.Errorf("upstream %q: pool is nil", name)
	}
	if lb == nil {
		return Upstream{}, fmt.Errorf("upstream %q: balancer is nil", name)
	}

	up := Upstream{
		Name:     name,
		Pool:     pool,
		Prober:   pro,
		Balancer: lb,
	}
	if pro == nil || !pro.Enabled {
		return up, nil
	}
	if pro.Pool != pool {
		return Upstream{}, fmt.Errorf("upstream %q: prober must use the upstream pool", name)
	}
	if pro.Interval <= 0 {
		return Upstream{}, fmt.Errorf("upstream %q: prober interval must be positive", name)
	}
	if pro.Client == nil || pro.BackendPings == nil {
		return Upstream{}, fmt.Errorf("upstream %q: prober is not initialized", name)
	}

	ctx, cancel := context.WithCancel(context.Background())
	up.cancelProbe = cancel
	go pro.Start(ctx)

	return up, nil
}

// StopProbing cancels health probes without canceling proxied requests.
func (u Upstream) StopProbing() {
	if u.cancelProbe != nil {
		u.cancelProbe()
	}
}

// Snapshot copies the balancer and its pool together. It does not include the
// running prober or the ability to stop it.
func (u Upstream) Snapshot() Upstream {
	lb, pool := u.Balancer.Clone()
	return Upstream{Name: u.Name, Pool: pool, Balancer: lb}
}
