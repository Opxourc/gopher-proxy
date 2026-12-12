package balancer_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
)

func TestLeastConnectionsNextBackend(t *testing.T) {
	type backendState struct {
		active int
		alive  bool
	}
	tests := []struct {
		name   string
		states []backendState
		want   int // -1 means no backend should be selected.
	}{
		{name: "empty pool", want: -1},
		{name: "all unhealthy", states: []backendState{{active: 0, alive: false}}, want: -1},
		{
			name:   "skips unhealthy backend with fewer requests",
			states: []backendState{{active: 0, alive: false}, {active: 2, alive: true}},
			want:   1,
		},
		{
			name:   "ties favor the first backend in pool order",
			states: []backendState{{active: 2, alive: true}, {active: 2, alive: true}},
			want:   0,
		},
		{
			name:   "selects the backend with the fewest active requests",
			states: []backendState{{active: 3, alive: true}, {active: 1, alive: true}, {active: 2, alive: true}},
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := &backend.BackendPool{}
			for _, state := range tt.states {
				be, err := backend.NewBackend("http://backend.example", nil)
				if err != nil {
					t.Fatal(err)
				}
				be.SetAlive(state.alive)
				for range state.active {
					be.IncrementRequests()
				}
				pool.AddBackend(be)
			}

			var want *backend.Backend
			if tt.want >= 0 {
				want = pool.Backends[tt.want]
			}
			lc := balancer.NewLeastConnections(pool)
			if got := lc.NextBackend(); got != want {
				t.Errorf("NextBackend() = %p, want %p (pool index %d)", got, want, tt.want)
			}
		})
	}
}

type leastConnTransport func(*http.Request) (*http.Response, error)

func (f leastConnTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestLeastConnectionsTracksActiveRequests(t *testing.T) {
	pool := &backend.BackendPool{}
	lc := balancer.NewLeastConnections(pool)
	fallback, err := backend.NewBackend("http://fallback.example", nil)
	if err != nil {
		t.Fatal(err)
	}

	var primary *backend.Backend
	var transport http.RoundTripper = leastConnTransport(func(*http.Request) (*http.Response, error) {
		if got := primary.GetActiveRequests(); got != 1 {
			t.Errorf("active requests during forwarding = %d, want 1", got)
		}
		if got := lc.NextBackend(); got != fallback {
			t.Errorf("backend while primary is busy = %p, want fallback %p", got, fallback)
		}
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
	})
	primary, err = backend.NewBackend("http://primary.example", &transport)
	if err != nil {
		t.Fatal(err)
	}
	pool.AddBackend(primary)
	pool.AddBackend(fallback)

	handler := &proxy.Handler{Balancer: lc}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNoContent {
		t.Errorf("response status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := primary.GetActiveRequests(); got != 0 {
		t.Errorf("active requests after forwarding = %d, want 0", got)
	}
	if got := lc.NextBackend(); got != fallback {
		t.Errorf("first pick after forwarding = %p, want fallback %p", got, fallback)
	}
	if got := lc.NextBackend(); got != primary {
		t.Errorf("second pick after forwarding = %p, want primary %p", got, primary)
	}
}

func TestLeastConnectionsComparesLoadRelativeToWeight(t *testing.T) {
	light := &backend.Backend{Weight: 1}
	light.SetAlive(true)
	light.IncrementRequests()
	heavy := &backend.Backend{Weight: 3}
	heavy.SetAlive(true)
	heavy.IncrementRequests()
	heavy.IncrementRequests()
	lc := balancer.NewLeastConnections(&backend.BackendPool{
		Backends: []*backend.Backend{light, heavy},
	})

	if got := lc.NextBackend(); got != heavy {
		t.Errorf("with loads 1/1 and 2/3, selected %p, want %p", got, heavy)
	}
	heavy.IncrementRequests()
	heavy.IncrementRequests()
	if got := lc.NextBackend(); got != light {
		t.Errorf("with loads 1/1 and 4/3, selected %p, want %p", got, light)
	}
}
