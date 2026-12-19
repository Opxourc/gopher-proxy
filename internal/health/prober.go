package health

import (
	"context"
	"maps"
	"net/http"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/config"
)

// Prober periodically checks the health of the backends in its pool when enabled.
//
// It sends an HTTP request using the configured method and URL for each backend
// and counts the check as successful only if the response status is expected.
//
// A backend is marked alive after SuccessThreshold consecutive successes and
// marked unavailable after FailureThreshold consecutive failures.
type Prober struct {
	Enabled          bool
	FailureThreshold int
	SuccessThreshold int
	BackendPings     map[*backend.Backend]int
	ExpectedStatuses map[int]struct{}
	Method           string
	Client           *http.Client
	Pool             *backend.Pool
	Interval         time.Duration
}

// NewProber creates a new prober with the provided configuration and pool.
func NewProber(cfg config.ProberConfig, pool *backend.Pool) Prober {
	return Prober{
		Enabled:          cfg.Enabled,
		FailureThreshold: cfg.FailureThreshold,
		SuccessThreshold: cfg.SuccessThreshold,
		BackendPings:     make(map[*backend.Backend]int),
		ExpectedStatuses: maps.Clone(cfg.ExpectedStatuses),
		Method:           cfg.Method,
		Client:           &http.Client{Timeout: cfg.Timeout},
		Pool:             pool,
		Interval:         cfg.Interval,
	}
}

func (p *Prober) probe(ctx context.Context, be *backend.Backend) bool {
	if be.URL == nil {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, p.Method, be.URL.String(), nil)
	if err != nil {
		return false
	}

	resp, err := p.Client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	_, ok := p.ExpectedStatuses[resp.StatusCode]
	return ok
}

func (p *Prober) probeAll(ctx context.Context) {
	backends := p.Pool.Backends()
	members := make(map[*backend.Backend]struct{}, len(backends))
	for _, b := range backends {
		members[b] = struct{}{}
	}
	for b := range p.BackendPings {
		if _, present := members[b]; !present {
			delete(p.BackendPings, b)
		}
	}

	for _, b := range backends {
		if ctx.Err() != nil {
			return
		}
		if b == nil {
			continue
		}
		success := p.probe(ctx, b)
		if ctx.Err() != nil {
			return
		}
		cur := p.BackendPings[b]

		// Greater than and Less than operators are used without equals to prevent overflow.
		if success {
			if cur < 0 {
				cur = 0
			}
			if cur < p.SuccessThreshold {
				cur++
			}
		} else {
			if cur > 0 {
				cur = 0
			}
			if cur > -p.FailureThreshold {
				cur--
			}
		}

		p.BackendPings[b] = cur

		if cur <= -p.FailureThreshold {
			b.SetState(backend.StateOffline)
		} else if cur >= p.SuccessThreshold {
			b.SetState(backend.StateOnline)
		}
	}
}

// Start checks backend availability until ctx is canceled. A prober must not
// be started concurrently or reconfigured while running.
func (p *Prober) Start(ctx context.Context) {
	if !p.Enabled || p.Interval <= 0 || p.Pool == nil || p.Client == nil ||
		p.SuccessThreshold <= 0 || p.FailureThreshold <= 0 || ctx.Err() != nil {
		return
	}
	if p.BackendPings == nil {
		p.BackendPings = make(map[*backend.Backend]int)
	}

	t := time.NewTicker(p.Interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.probeAll(ctx)
		}
	}
}
