package gateway_test

import (
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/gateway"
)

func TestGatewayUsesNormalizedUpstreamNames(t *testing.T) {
	g := gateway.NewGateway(nil)
	p := &backend.Pool{}
	lb := balancer.NewRoundRobin(p)

	if err := g.Register("  ", lb, nil, p); err == nil {
		t.Fatal("expected registration of a blank name to fail")
	}
	if err := g.Register(" API ", lb, nil, p); err != nil {
		t.Fatal(err)
	}
	if err := g.Register("api", lb, nil, p); err == nil {
		t.Fatal("expected registration of an equivalent name to fail")
	}
	if g.Count() != 1 {
		t.Fatal("duplicate registration changed the gateway count")
	}
	u, ok := g.Get(" aPi ")
	if !ok || u.Name != "api" {
		t.Fatal("expected lookup by an equivalent name to find api")
	}
	if !g.Unregister(" API ") || g.Unregister("api") || g.Count() != 0 {
		t.Fatal("expected unregistration by an equivalent name to remove api once")
	}
	if u, ok := g.Get("api"); ok || u != nil {
		t.Fatalf("missing upstream = (%v, %v), want (nil, false)", u, ok)
	}
}

func TestGatewayInspectionsDoNotChangeLiveUpstreams(t *testing.T) {
	var g gateway.Gateway
	pool := &backend.Pool{}

	if err := g.Register("api", balancer.NewRoundRobin(pool), nil, pool); err != nil {
		t.Fatal(err)
	}
	up, ok := g.Get("api")
	if !ok {
		t.Fatal("expected api to be registered")
	}

	up.Pool.Add(&backend.Backend{})
	list := g.Upstreams()
	listed, ok := list["api"]
	if !ok || listed.Pool.Count() != 0 {
		t.Fatal("changing a lookup snapshot affected the listed upstream")
	}

	listed.Pool.Add(&backend.Backend{})
	delete(list, "api")

	if pool.Count() != 0 || g.Count() != 1 {
		t.Fatal("changing inspection snapshots affected the live gateway")
	}
}
