package balancer_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func newTestBalancer(t *testing.T, algorithm balancer.Algorithm, pool *backend.Pool) balancer.Balancer {
	t.Helper()
	b, err := balancer.NewBalancer(algorithm, pool)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAlgorithmIdentifiesSelectionMode(t *testing.T) {
	for _, algorithm := range []balancer.Algorithm{
		balancer.AlgoRoundRobin,
		balancer.AlgoRoundRobinWeighted,
		balancer.AlgoLeastConnections,
		balancer.AlgoLeastConnectionsWeighted,
		balancer.AlgoRandom,
	} {
		t.Run(string(algorithm), func(t *testing.T) {
			b := newTestBalancer(t, algorithm, &backend.Pool{})
			if got := b.Algorithm(); got != algorithm {
				t.Errorf("Algorithm() = %q, want %q", got, algorithm)
			}
			cloned, _ := b.Clone()
			if got := cloned.Algorithm(); got != algorithm {
				t.Errorf("cloned Algorithm() = %q, want %q", got, algorithm)
			}
		})
	}
	if _, err := balancer.NewBalancer("unknown", &backend.Pool{}); err == nil {
		t.Fatal("expected an unknown algorithm error")
	}
}
