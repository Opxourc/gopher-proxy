package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestNextBackendSkipsUnhealthyBackends(t *testing.T) {
	pool := &backend.BackendPool{}
	rr := balancer.NewRoundRobin(pool)
	backends := make([]*backend.Backend, 3)
	for i := range backends {
		var err error
		backends[i], err = backend.NewBackend("http://backend-"+string(rune('a'+i)), nil)
		if err != nil {
			t.Fatal(err)
		}
		pool.AddBackend(backends[i])
	}

	backends[1].SetAlive(false)

	if got := rr.NextBackend(); got != backends[0] {
		t.Fatalf("first backend = %p, want %p", got, backends[0])
	}
	if got := rr.NextBackend(); got != backends[2] {
		t.Fatalf("second backend = %p, want %p", got, backends[2])
	}
	if got := rr.NextBackend(); got != backends[0] {
		t.Fatalf("third backend = %p, want %p", got, backends[0])
	}
}

func TestNextBackendReturnsNilWhenAllBackendsAreUnhealthy(t *testing.T) {
	pool := &backend.BackendPool{}
	rr := balancer.NewRoundRobin(pool)
	backend, err := backend.NewBackend("http://backend", nil)
	if err != nil {
		t.Fatal(err)
	}
	backend.SetAlive(false)
	pool.AddBackend(backend)

	if got := rr.NextBackend(); got != nil {
		t.Fatalf("backend = %p, want nil", got)
	}
}
