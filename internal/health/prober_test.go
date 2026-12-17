package health

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/config"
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

func TestProbeThresholdsAndResponseCleanup(t *testing.T) {
	be, err := backend.NewBackend("http://backend.example", nil)
	if err != nil {
		t.Fatal(err)
	}

	pool := &backend.Pool{}
	pool.Add(be)

	pro := NewProber(config.ProberConfig{
		Method: http.MethodGet, SuccessThreshold: 2, FailureThreshold: 2,
		ExpectedStatuses: map[int]struct{}{http.StatusOK: {}},
	}, pool)

	for i, step := range []struct {
		status int
		alive  bool
	}{
		{http.StatusServiceUnavailable, true},
		{http.StatusOK, true},
		{http.StatusServiceUnavailable, true},
		{http.StatusServiceUnavailable, false},
		{http.StatusOK, false},
		{http.StatusOK, true},
	} {
		body := &trackedBody{Reader: strings.NewReader("health response")}
		pro.Client.Transport = probeTransport(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: step.status, Body: body}, nil
		})
		pro.probeAll(t.Context())
		if be.IsAlive() != step.alive || !body.closed {
			t.Fatalf("probe %d: alive=%v (want %v), response closed=%v", i+1, be.IsAlive(), step.alive, body.closed)
		}
	}

	pool.Delete(be.ID)
	pro.probeAll(t.Context())
	if len(pro.BackendPings) != 0 {
		t.Fatal("removed backend retained its probe history")
	}
}

func TestCanceledProbeLeavesBackendHealthUnchanged(t *testing.T) {
	be, err := backend.NewBackend("http://backend.example", nil)
	if err != nil {
		t.Fatal(err)
	}

	pool := &backend.Pool{}
	pool.Add(be)
	p := NewProber(config.ProberConfig{
		Method: http.MethodGet, SuccessThreshold: 1, FailureThreshold: 1,
	}, pool)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	p.Client.Transport = probeTransport(func(r *http.Request) (*http.Response, error) {
		cancel()
		return nil, r.Context().Err()
	})

	p.probeAll(ctx)
	if !be.IsAlive() || len(p.BackendPings) != 0 {
		t.Fatal("cancellation was counted as a failed probe")
	}
}

func TestDisabledProberDoesNotRequireInterval(t *testing.T) {
	p := Prober{}
	p.Start(t.Context())
}

type probeTransport func(*http.Request) (*http.Response, error)

func (p probeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return p(r)
}

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}
