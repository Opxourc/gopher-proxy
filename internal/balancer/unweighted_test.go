package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestWeightlessAlgorithmsUseOnlyOnlineMembers(t *testing.T) {
	for _, algo := range []balancer.Algorithm{
		balancer.AlgoRoundRobin,
		balancer.AlgoLeastConnections,
		balancer.AlgoRandom,
	} {
		t.Run(string(algo), func(t *testing.T) {
			pool := &backend.Pool{}
			b, err := balancer.NewBalancer(algo, pool)
			if err != nil {
				t.Fatal(err)
			}
			if got := b.Next(); got != nil {
				t.Fatalf("empty pool selected %p", got)
			}

			offline := &backend.Backend{Weight: 100}
			online := &backend.Backend{Weight: 0}
			online.SetState(backend.StateOnline)
			pool.Add(nil)
			pool.Add(offline)
			pool.Add(online)
			if got := b.Next(); got != online {
				t.Fatalf("selected %p, want online backend %p", got, online)
			}

			cloned, clonedPool := b.Clone()
			online.SetState(backend.StateOffline)
			if got := b.Next(); got != nil {
				t.Fatalf("offline pool selected %p", got)
			}
			want := clonedPool.Backends()[2]
			if got := cloned.Next(); got != want || got == online {
				t.Fatalf("clone selected %p, want cloned backend %p", got, want)
			}
		})
	}
}

func TestUnweightedRoundRobinCyclesAndClonesPosition(t *testing.T) {
	first := &backend.Backend{Weight: 1}
	second := &backend.Backend{Weight: 100}
	first.SetState(backend.StateOnline)
	second.SetState(backend.StateOnline)
	b := newTestBalancer(t, balancer.AlgoRoundRobin, backend.NewPool([]*backend.Backend{first, nil, second}))

	if got := b.Next(); got != first {
		t.Fatalf("first pick = %p, want %p", got, first)
	}
	cloned, clonedPool := b.Clone()
	if got, want := cloned.Next(), clonedPool.Backends()[2]; got != want {
		t.Fatalf("clone's next pick = %p, want %p", got, want)
	}
	for _, want := range []*backend.Backend{second, first, second} {
		if got := b.Next(); got != want {
			t.Fatalf("next pick = %p, want %p", got, want)
		}
	}
}

func TestUnweightedLeastConnectionsComparesRawCounts(t *testing.T) {
	light := &backend.Backend{Weight: 1}
	heavy := &backend.Backend{Weight: 100}
	light.SetState(backend.StateOnline)
	heavy.SetState(backend.StateOnline)
	light.IncInFlight()
	heavy.IncInFlight()
	heavy.IncInFlight()
	b := newTestBalancer(t, balancer.AlgoLeastConnections, backend.NewPool([]*backend.Backend{heavy, light}))

	if got := b.Next(); got != light {
		t.Fatalf("with 2 vs. 1 active requests, selected %p, want %p", got, light)
	}
	heavy.DecInFlight()
	if got := b.Next(); got != heavy {
		t.Fatalf("with equal active requests, selected %p, want first backend %p", got, heavy)
	}
}
