package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestSmoothWeightedSelection(t *testing.T) {
	for _, algorithm := range []balancer.Algorithm{
		balancer.AlgoRoundRobinWeighted,
		balancer.AlgoLeastConnectionsWeighted,
	} {
		t.Run(string(algorithm), func(t *testing.T) {
			pool := &backend.Pool{}

			for _, weight := range []int{5, 2, 0, -1, 100} {
				be := &backend.Backend{Weight: weight}

				if weight != 100 {
					be.SetState(backend.StateOnline)
				}

				// Both eligible backends have the same normalized load.
				for range weight {
					be.IncInFlight()
				}

				pool.Add(be)
			}

			b := newTestBalancer(t, algorithm, pool)
			// Each cycle gives the heavier backend five picks and the lighter
			// backend two, without assigning all five heavier picks in a row.
			want := []int{0, 1, 0, 0, 0, 1, 0}

			for cycle := range 2 {
				for pick, index := range want {
					if got := b.Next(); got != pool.Backends()[index] {
						t.Fatalf("cycle %d, pick %d: selected %p, want backend %d (%p)",
							cycle+1, pick+1, got, index, pool.Backends()[index],
						)
					}
				}
			}
		})
	}
}
