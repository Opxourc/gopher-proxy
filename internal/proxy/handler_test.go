package proxy_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
)

func createServer(t *testing.T) *httptest.Server {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

func TestRejectRequestsIfEmptyPool(t *testing.T) {
	pool := &backend.Pool{}

	req := httptest.NewRequest(http.MethodHead, "/api", nil)
	rec := httptest.NewRecorder()

	lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, pool)
	if err != nil {
		t.Fatal(err)
	}

	handler := proxy.NewReverseProxy(nil).Handler(func() balancer.Balancer { return lb })
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf(
			"wanted status code %d, got %d",
			http.StatusServiceUnavailable,
			rec.Code,
		)
	}
}

func TestRequestForwarding(t *testing.T) {
	pool := &backend.Pool{}

	for range 2 {
		server, err := backend.NewBackend(createServer(t).URL, 1)
		if err != nil {
			t.Fatal(err)
		}

		pool.Add(server)
	}

	lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, pool)
	if err != nil {
		t.Fatal(err)
	}

	handler := proxy.NewReverseProxy(nil).Handler(func() balancer.Balancer { return lb })
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client := server.Client()
	client.Timeout = 5 * time.Second

	for i := range 5 {
		resp, err := client.Head(server.URL + "/api")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf(
				"request %d, request status code %d, got %d",
				i+1, http.StatusOK, resp.StatusCode,
			)
		}
	}
}
