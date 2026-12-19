package gateway_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/gateway"
)

func TestGatewayUsesNormalizedUpstreamNames(t *testing.T) {
	g := gateway.NewGateway(nil, nil)
	p := &backend.Pool{}
	lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, p)
	if err != nil {
		t.Fatal(err)
	}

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

func TestGatewayRoutesHostnamesToLiveUpstreams(t *testing.T) {
	routes := map[string]string{
		"api.example":     " API ",
		"static.example.": "assets",
	}
	g := gateway.NewGateway(nil, routes)
	delete(routes, "api.example")
	for _, name := range []string{"api", "assets"} {
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, name+r.URL.Path)
		}))
		t.Cleanup(target.Close)
		be, err := backend.NewBackend(target.URL, 1)
		if err != nil {
			t.Fatal(err)
		}
		pool := &backend.Pool{}
		pool.Add(be)
		lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, pool)
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Register(name, lb, nil, pool); err != nil {
			t.Fatal(err)
		}
	}

	for _, route := range []struct {
		host string
		body string
	}{
		{"API.example:8080", "api/items"},
		{"static.example.", "assets/items"},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/items", nil)
		req.Host = route.host
		g.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != route.body {
			t.Errorf("response = %d %q, want 200 %q", w.Code, w.Body.String(), route.body)
		}
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://unknown.example/items", nil)
	req.Header.Set("X-Forwarded-Host", "api.example")
	g.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("unmatched host returned %d, want 404", w.Code)
	}

	if !g.Unregister("api") {
		t.Fatal("api was not removed")
	}
	w = httptest.NewRecorder()
	g.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://api.example/items", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("removed upstream returned %d, want 503", w.Code)
	}
}

func TestGatewayInspectionsDoNotChangeLiveUpstreams(t *testing.T) {
	var g gateway.Gateway
	pool := &backend.Pool{}

	lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, pool)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Register("api", lb, nil, pool); err != nil {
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
