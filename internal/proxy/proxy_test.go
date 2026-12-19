package proxy_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRoundTripper(t *testing.T) {
	const (
		target string = "http://backend.example/api"
		body   string = "custom transport response"
		item   string = "/items?q=1"
		route  string = target + item
	)

	var transport http.RoundTripper = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.URL.String(); got != route {
			t.Errorf("forwarded URL = %q, want %q", got, route)
		}
		if got := r.Host; got != "gateway.example" {
			t.Errorf("forwarded Host = %q, want gateway.example", got)
		}
		if got := r.Header.Get("X-Forwarded-For"); got != "192.0.2.1" {
			t.Errorf("forwarded client IP = %q, want 192.0.2.1", got)
		}

		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})

	be, err := backend.NewBackend(target, 1)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "http://gateway.example"+item, nil)

	r.Header.Set("X-Forwarded-For", "198.51.100.1")
	proxyHandler(t, be, transport).ServeHTTP(w, r)

	if w.Code != http.StatusCreated || w.Body.String() != body {
		t.Errorf("response = %d %q, want %d %q", w.Code, w.Body.String(), http.StatusCreated, body)
	}
}

func TestProxyErrorHandler(t *testing.T) {
	clientCtx, cancelClient := context.WithCancel(context.Background())
	defer cancelClient()

	deadlineCtx, cancelDeadline := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelDeadline()

	tests := []struct {
		name      string
		ctx       context.Context
		forward   roundTripperFunc
		wantCode  int
		wantState backend.State
	}{
		{
			name: "client cancels during forwarding",
			ctx:  clientCtx,
			forward: func(r *http.Request) (*http.Response, error) {
				cancelClient()
				return nil, r.Context().Err()
			},
			wantState: backend.StateOnline,
		},
		{
			name: "request deadline exceeded",
			ctx:  deadlineCtx,
			forward: func(r *http.Request) (*http.Response, error) {
				return nil, r.Context().Err()
			},
			wantCode:  http.StatusGatewayTimeout,
			wantState: backend.StateOnline,
		},
		{
			name: "backend times out while request is active",
			ctx:  context.Background(),
			forward: func(*http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("read upstream response: %w", os.ErrDeadlineExceeded)
			},
			wantCode:  http.StatusGatewayTimeout,
			wantState: backend.StateOffline,
		},
		{
			name: "upstream closes unexpectedly",
			ctx:  context.Background(),
			forward: func(*http.Request) (*http.Response, error) {
				return nil, io.ErrUnexpectedEOF
			},
			wantCode:  http.StatusBadGateway,
			wantState: backend.StateOffline,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			be, err := backend.NewBackend("http://backend.example", 1)
			if err != nil {
				t.Fatal(err)
			}

			w := httptest.NewRecorder()
			w.Code = 0 // Distinguish no write from an implicit 200 response.
			proxyHandler(t, be, tt.forward).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(tt.ctx))

			wantBody := ""
			if tt.wantCode != 0 {
				wantBody = http.StatusText(tt.wantCode) + "\n"
			}
			if w.Code != tt.wantCode || w.Body.String() != wantBody {
				t.Errorf("response = %d %q, want %d %q", w.Code, w.Body.String(), tt.wantCode, wantBody)
			}
			if got := be.State(); got != tt.wantState {
				t.Errorf("backend state = %s, want %s", got, tt.wantState)
			}
			if got := be.Inflight(); got != 0 {
				t.Errorf("active requests after forwarding error = %d, want 0", got)
			}
		})
	}
}

func proxyHandler(t *testing.T, be *backend.Backend, transport http.RoundTripper) http.Handler {
	t.Helper()

	pool := &backend.Pool{}
	pool.Add(be)

	lb, err := balancer.NewBalancer(balancer.AlgoRoundRobinWeighted, pool)
	if err != nil {
		t.Fatal(err)
	}

	return proxy.NewReverseProxy(transport).Handler(func() balancer.Balancer { return lb })
}
