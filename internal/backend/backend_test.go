package backend_test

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
)

// roundTripperFunc implements http.RoundTripper using a function
// type instead of a struct. Calls to RoundTrip are delegated
// directly to the underlying function.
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
		return &http.Response{
			StatusCode: http.StatusCreated,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})

	be, err := backend.NewBackend(target, &transport)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	be.ReverseProxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, item, nil))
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
		wantAlive bool
	}{
		{
			name: "client cancels during forwarding",
			ctx:  clientCtx,
			forward: func(r *http.Request) (*http.Response, error) {
				cancelClient()
				return nil, r.Context().Err()
			},
			wantAlive: true,
		},
		{
			name: "request deadline exceeded",
			ctx:  deadlineCtx,
			forward: func(r *http.Request) (*http.Response, error) {
				return nil, r.Context().Err()
			},
			wantCode:  http.StatusGatewayTimeout,
			wantAlive: true,
		},
		{
			name: "backend times out while request is active",
			ctx:  context.Background(),
			forward: func(*http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("read upstream response: %w", os.ErrDeadlineExceeded)
			},
			wantCode: http.StatusGatewayTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var transport http.RoundTripper = tt.forward
			be, err := backend.NewBackend("http://backend.example", &transport)
			if err != nil {
				t.Fatal(err)
			}

			w := httptest.NewRecorder()
			w.Code = 0 // Distinguish no write from an implicit 200 response.
			be.ReverseProxy.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(tt.ctx))

			wantBody := ""
			if tt.wantCode != 0 {
				wantBody = http.StatusText(tt.wantCode) + "\n"
			}
			if w.Code != tt.wantCode || w.Body.String() != wantBody {
				t.Errorf("response = %d %q, want %d %q", w.Code, w.Body.String(), tt.wantCode, wantBody)
			}
			if got := be.IsAlive(); got != tt.wantAlive {
				t.Errorf("backend alive = %t, want %t", got, tt.wantAlive)
			}
		})
	}
}
