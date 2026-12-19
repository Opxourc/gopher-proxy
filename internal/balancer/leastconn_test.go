package balancer_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
)

func TestLeastConnectionsNext(t *testing.T) {
	type backendState struct {
		active int
		state  backend.State
	}

	tests := []struct {
		name   string
		states []backendState
		want   int // -1 means no backend should be selected.
	}{
		{
			name: "empty pool",
			want: -1,
		},
		{
			name:   "all unhealthy",
			states: []backendState{{active: 0, state: backend.StateOffline}},
			want:   -1,
		},
		{
			name:   "skips unhealthy backend with fewer requests",
			states: []backendState{{active: 0, state: backend.StateOffline}, {active: 2, state: backend.StateOnline}},
			want:   1,
		},
		{
			name:   "ties favor the first backend in pool order",
			states: []backendState{{active: 2, state: backend.StateOnline}, {active: 2, state: backend.StateOnline}},
			want:   0,
		},
		{
			name:   "selects the backend with the fewest active requests",
			states: []backendState{{active: 3, state: backend.StateOnline}, {active: 1, state: backend.StateOnline}, {active: 2, state: backend.StateOnline}},
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := &backend.Pool{}

			for _, state := range tt.states {
				be, err := backend.NewBackend("http://backend.example", 1)
				if err != nil {
					t.Fatal(err)
				}

				be.SetState(state.state)
				for range state.active {
					be.IncInFlight()
				}

				pool.Add(be)
			}

			var want *backend.Backend
			if tt.want >= 0 {
				want = pool.Backends()[tt.want]
			}

			lc := newTestBalancer(t, balancer.AlgoLeastConnectionsWeighted, pool)
			if got := lc.Next(); got != want {
				t.Errorf("Next() = %p, want %p (pool index %d)", got, want, tt.want)
			}
		})
	}
}

type leastConnTransport func(*http.Request) (*http.Response, error)

func (f leastConnTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestLeastConnectionsTracksActiveRequests(t *testing.T) {
	pool := &backend.Pool{}
	lc := newTestBalancer(t, balancer.AlgoLeastConnectionsWeighted, pool)
	fallback, err := backend.NewBackend("http://fallback.example", 1)
	if err != nil {
		t.Fatal(err)
	}

	primary, err := backend.NewBackend("http://primary.example", 1)
	if err != nil {
		t.Fatal(err)
	}
	var transport http.RoundTripper = leastConnTransport(func(*http.Request) (*http.Response, error) {
		if got := primary.Inflight(); got != 1 {
			t.Errorf("active requests during forwarding = %d, want 1", got)
		}
		if got := lc.Next(); got != fallback {
			t.Errorf("backend while primary is busy = %p, want fallback %p", got, fallback)
		}
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
	})
	pool.Add(primary)
	pool.Add(fallback)

	handler := proxy.NewReverseProxy(transport).Handler(func() balancer.Balancer { return lc })
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNoContent {
		t.Errorf("response status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := primary.Inflight(); got != 0 {
		t.Errorf("active requests after forwarding = %d, want 0", got)
	}
	if got := lc.Next(); got != fallback {
		t.Errorf("first pick after forwarding = %p, want fallback %p", got, fallback)
	}
	if got := lc.Next(); got != primary {
		t.Errorf("second pick after forwarding = %p, want primary %p", got, primary)
	}
}

func TestLeastConnectionsComparesLoadRelativeToWeight(t *testing.T) {
	light := &backend.Backend{Weight: 1}
	light.SetState(backend.StateOnline)
	light.IncInFlight()

	heavy := &backend.Backend{Weight: 3}
	heavy.SetState(backend.StateOnline)
	heavy.IncInFlight()
	heavy.IncInFlight()

	lc := newTestBalancer(
		t,
		balancer.AlgoLeastConnectionsWeighted,
		backend.NewPool([]*backend.Backend{light, heavy}),
	)

	if got := lc.Next(); got != heavy {
		t.Errorf("with loads 1/1 and 2/3, selected %p, want %p", got, heavy)
	}

	heavy.IncInFlight()
	heavy.IncInFlight()

	if got := lc.Next(); got != light {
		t.Errorf("with loads 1/1 and 4/3, selected %p, want %p", got, light)
	}
}
