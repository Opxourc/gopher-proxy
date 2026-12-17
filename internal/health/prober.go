package health

import (
	"context"
	"net/http"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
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

func (p *Prober) probe(ctx context.Context, be *backend.Backend) bool {
	req, err := http.NewRequestWithContext(ctx, p.Method, be.URL.String(), nil)
	if err != nil {
		return false
	}

	resp, err := p.Client.Do(req)
	if err != nil {
		return false
	}

	if _, ok := p.ExpectedStatuses[resp.StatusCode]; !ok {
		return false
	}

	return true
}

func (p *Prober) probeAll(ctx context.Context) {
	for _, b := range p.Pool.Backends() {
		cur := p.BackendPings[b]

		// Greater than and Less than operators are used without equals to prevent overflow.
		if p.probe(ctx, b) {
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
			b.SetAlive(false)
		} else if cur >= p.SuccessThreshold {
			b.SetAlive(true)
		}
	}
}

// Start begins checks the avaliability of backends in a pool.
// This should be ran in a seperate gorountine so it's non-blocking.
func (p *Prober) Start(ctx context.Context) {
	t := time.NewTicker(p.Interval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !p.Enabled {
				continue
			}
			p.probeAll(ctx)
		}
	}
}
