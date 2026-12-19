package balancer

import (
	"math/rand/v2"
	"slices"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

type random struct {
	pool *backend.Pool
}

func newRandom(pool *backend.Pool) *random {
	return &random{pool: pool}
}

func (r *random) Algorithm() Algorithm {
	return AlgoRandom
}

func (r *random) Clone() (Balancer, *backend.Pool) {
	pool := r.pool.Clone()
	return newRandom(pool), pool
}

func (r *random) Next() *backend.Backend {
	candidates := slices.DeleteFunc(r.pool.Backends(), func(be *backend.Backend) bool {
		return !isOnline(be)
	})

	if len(candidates) == 0 {
		return nil
	}

	return candidates[rand.IntN(len(candidates))]
}
