package upstream_test

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/upstream"
)

func TestUpstreamsClonesLiveEntries(t *testing.T) {
	be, err := backend.NewBackend("http://backend.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	pool := &backend.Pool{}
	pool.Add(be)
	registry := upstream.NewRegistry()
	if err := registry.Add("api", balancer.AlgoRoundRobin, pool); err != nil {
		t.Fatal(err)
	}

	entries := registry.Upstreams()
	entry := entries["api"]
	delete(entries, "api")
	live, found := registry.Get("api")
	if !found || entry.Pool == pool || entry.Balancer == live.Balancer {
		t.Fatal("listing shares live services or changed registry membership")
	}
	members := entry.Pool.Backends()
	if len(members) != 1 {
		t.Fatalf("cloned pool has %d backends, want 1", len(members))
	}
	cloned := members[0]
	if cloned == be || cloned.URL == be.URL || cloned.ReverseProxy == be.ReverseProxy {
		t.Fatal("cloned backend shares live state")
	}
	if got := entry.Balancer.NextBackend(); got != cloned {
		t.Fatal("cloned balancer did not select from its cloned pool")
	}
	cloned.URL.Host = "changed.example"
	cloned.ReverseProxy.ErrorHandler(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil), io.EOF)
	if cloned.IsAlive() || !be.IsAlive() || be.URL.Host != "backend.example" {
		t.Fatal("changing the cloned backend affected live state")
	}
	entry.Pool.Delete(cloned.ID)
	if pool.Count() != 1 {
		t.Fatal("changing cloned pool membership affected the live pool")
	}
}
