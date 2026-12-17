package upstream_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/config"
	"github.com/Opxourc/gopher-proxy/internal/health"
	"github.com/Opxourc/gopher-proxy/internal/upstream"
)

func TestSnapshotClonesLiveServices(t *testing.T) {
	be, err := backend.NewBackend("http://backend.example", nil)
	if err != nil {
		t.Fatal(err)
	}

	pool := &backend.Pool{}
	pool.Add(be)
	live, err := upstream.New("api", balancer.NewRoundRobin(pool), nil, pool)
	if err != nil {
		t.Fatal(err)
	}

	entry := live.Snapshot()
	if entry.Pool == pool || entry.Balancer == live.Balancer {
		t.Fatal("snapshot shares live services")
	}

	members := entry.Pool.Backends()
	if len(members) != 1 {
		t.Fatalf("cloned pool has %d backends, want 1", len(members))
	}

	cloned := members[0]
	if cloned == be || cloned.URL == be.URL || cloned.ReverseProxy == be.ReverseProxy {
		t.Fatal("cloned backend shares live state")
	}
	if got := entry.Balancer.NextBackend(); got != cloned {
		t.Fatal("cloned balancer did not select from its cloned pool")
	}

	cloned.URL.Host = "changed.example"
	cloned.ReverseProxy.ErrorHandler(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil), io.EOF)
	if cloned.IsAlive() || !be.IsAlive() || be.URL.Host != "backend.example" {
		t.Fatal("changing the cloned backend affected live state")
	}

	entry.Pool.Delete(cloned.ID)
	if pool.Count() != 1 {
		t.Fatal("changing cloned pool membership affected the live pool")
	}
}

func TestUpstreamCancelsActiveProbe(t *testing.T) {
	be, err := backend.NewBackend("http://backend.example", nil)
	if err != nil {
		t.Fatal(err)
	}

	pool := &backend.Pool{}
	pool.Add(be)
	started := make(chan context.Context, 1)
	prober := health.NewProber(config.ProberConfig{
		Enabled:          true,
		Interval:         time.Millisecond,
		Method:           http.MethodHead,
		SuccessThreshold: 1,
		FailureThreshold: 1,
	}, pool)

	prober.Client.Transport = probeTransport(func(r *http.Request) (*http.Response, error) {
		select {
		case started <- r.Context():
		default:
		}
		<-r.Context().Done()
		return nil, r.Context().Err()
	})

	up, err := upstream.New("api", balancer.NewRoundRobin(pool), &prober, pool)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(up.StopProbing)

	var probe context.Context
	select {
	case probe = <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("upstream did not start the prober")
	}

	up.StopProbing()
	select {
	case <-probe.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("stopping the prober did not cancel the in-flight probe")
	}
}

func TestNewRejectsInvalidComponents(t *testing.T) {
	p := &backend.Pool{}
	lb := balancer.NewRoundRobin(p)

	for _, tt := range []struct {
		name   string
		pool   *backend.Pool
		lb     balancer.Balancer
		prober *health.Prober
	}{
		{name: "nil pool", lb: lb},
		{name: "nil balancer", pool: p},
		{name: "wrong probe pool", pool: p, lb: lb,
			prober: &health.Prober{Enabled: true, Pool: &backend.Pool{}, Interval: time.Second}},
		{name: "invalid probe interval", pool: p, lb: lb,
			prober: &health.Prober{Enabled: true, Pool: p}},
		{name: "uninitialized prober", pool: p, lb: lb,
			prober: &health.Prober{Enabled: true, Pool: p, Interval: time.Second}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if u, err := upstream.New("api", tt.lb, tt.prober, tt.pool); err == nil {
				u.StopProbing()
				t.Fatal("expected upstream creation to fail")
			}
		})
	}
}

type probeTransport func(*http.Request) (*http.Response, error)

func (p probeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return p(r)
}
