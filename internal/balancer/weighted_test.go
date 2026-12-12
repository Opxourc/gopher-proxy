package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestSmoothWeightedSelection(t *testing.T) {
	for _, tt := range []struct {
		name string
		new  func(*backend.BackendPool) balancer.Balancer
	}{
		{"round robin", func(p *backend.BackendPool) balancer.Balancer { return balancer.NewRoundRobin(p) }},
		{"least connections", func(p *backend.BackendPool) balancer.Balancer { return balancer.NewLeastConnections(p) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pool := &backend.BackendPool{}
			for _, weight := range []int{5, 2, 0, -1, 100} {
				be := &backend.Backend{Weight: weight}
				be.SetAlive(weight != 100)
				// Both eligible backends have the same normalized load.
				for range weight {
					be.IncrementRequests()
				}
				pool.AddBackend(be)
			}

			b := tt.new(pool)
			// Each cycle gives the heavier backend five picks and the lighter
			// backend two, without assigning all five heavier picks in a row.
			want := []int{0, 1, 0, 0, 0, 1, 0}
			for cycle := range 2 {
				for pick, index := range want {
					if got := b.NextBackend(); got != pool.Backends[index] {
						t.Fatalf("cycle %d, pick %d: selected %p, want backend %d (%p)",
							cycle+1, pick+1, got, index, pool.Backends[index])
					}
				}
			}
		})
	}
}
