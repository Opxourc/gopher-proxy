package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestNextSkipsUnhealthyBackends(t *testing.T) {
	pool := &backend.Pool{}
	rr := newTestBalancer(t, balancer.AlgoRoundRobinWeighted, pool)

	backends := make([]*backend.Backend, 3)

	for i := range backends {
		var err error
		backends[i], err = backend.NewBackend("http://backend-"+string(rune('a'+i)), 1)
		if err != nil {
			t.Fatal(err)
		}

		pool.Add(backends[i])
	}

	backends[1].SetState(backend.StateOffline)

	if got := rr.Next(); got != backends[0] {
		t.Fatalf("first backend = %p, want %p", got, backends[0])
	}
	if got := rr.Next(); got != backends[2] {
		t.Fatalf("second backend = %p, want %p", got, backends[2])
	}
	if got := rr.Next(); got != backends[0] {
		t.Fatalf("third backend = %p, want %p", got, backends[0])
	}
}

func TestNextReturnsNilWhenAllBackendsAreUnhealthy(t *testing.T) {
	pool := &backend.Pool{}
	rr := newTestBalancer(t, balancer.AlgoRoundRobinWeighted, pool)

	be, err := backend.NewBackend("http://backend", 1)
	if err != nil {
		t.Fatal(err)
	}

	be.SetState(backend.StateOffline)
	pool.Add(be)

	if got := rr.Next(); got != nil {
		t.Fatalf("backend = %p, want nil", got)
	}
}
