package health_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/health"
)

func TestCheckBackend(t *testing.T) {
	t.Setenv("HEALTH_ROUTE", "/health")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	be, err := backend.NewBackend(server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}

	pool := &backend.BackendPool{}
	pool.AddBackend(be)

	checker := health.HealthChecker{
		Pool:     pool,
		Interval: time.Second * 5,
		Client:   server.Client(),
	}

	checker.CheckBackend(pool.Backends[0])

	if !pool.Backends[0].IsAlive() {
		t.Fatal("backend was marked unhealthy after receiving a 200 OK response")
	}
}
