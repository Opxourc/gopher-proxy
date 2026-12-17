package health

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

func TestProberMarksBackendAlive(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("HEAD /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	be, err := backend.NewBackend(server.URL+"/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	be.SetAlive(false)

	pool := &backend.Pool{}
	pool.Add(be)

	prober := Prober{
		Pool:             pool,
		Client:           server.Client(),
		Method:           http.MethodHead,
		ExpectedStatuses: map[int]struct{}{http.StatusOK: {}},
		BackendPings:     make(map[*backend.Backend]int),
		SuccessThreshold: 1,
		FailureThreshold: 1,
	}

	prober.probeAll(t.Context())

	if !be.IsAlive() {
		t.Fatal("backend was not marked alive after receiving a 200 OK response")
	}
}
