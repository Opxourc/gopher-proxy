package backend_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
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
	pool := &backend.BackendPool{}

	req := httptest.NewRequest(http.MethodHead, "/api", nil)
	rec := httptest.NewRecorder()

	pool.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf(
			"wanted status code %d, got %d",
			http.StatusServiceUnavailable,
			rec.Code,
		)
	}
}

func TestRequestForwarding(t *testing.T) {
	pool := &backend.BackendPool{}

	for range 2 {
		server, err := backend.NewBackend(createServer(t).URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		pool.AddBackend(server)
	}

	server := httptest.NewServer(pool)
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

func TestNextBackendSkipsUnhealthyBackends(t *testing.T) {
	pool := &backend.BackendPool{}
	backends := make([]*backend.Backend, 3)
	for i := range backends {
		var err error
		backends[i], err = backend.NewBackend("http://backend-"+string(rune('a'+i)), nil)
		if err != nil {
			t.Fatal(err)
		}
		pool.AddBackend(backends[i])
	}

	backends[1].SetAlive(false)

	if got := pool.NextBackend(); got != backends[0] {
		t.Fatalf("first backend = %p, want %p", got, backends[0])
	}
	if got := pool.NextBackend(); got != backends[2] {
		t.Fatalf("second backend = %p, want %p", got, backends[2])
	}
	if got := pool.NextBackend(); got != backends[0] {
		t.Fatalf("third backend = %p, want %p", got, backends[0])
	}
}

func TestNextBackendReturnsNilWhenAllBackendsAreUnhealthy(t *testing.T) {
	pool := &backend.BackendPool{}
	backend, err := backend.NewBackend("http://backend", nil)
	if err != nil {
		t.Fatal(err)
	}
	backend.SetAlive(false)
	pool.AddBackend(backend)

	if got := pool.NextBackend(); got != nil {
		t.Fatalf("backend = %p, want nil", got)
	}
}
