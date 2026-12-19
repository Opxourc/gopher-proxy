package proxy

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

type backendKey struct{}

// ReverseProxy forwards requests to backends using a shared HTTP transport.
type ReverseProxy struct {
	proxy *httputil.ReverseProxy
}

// NewReverseProxy creates a proxy. A nil transport uses http.DefaultTransport.
func NewReverseProxy(transport http.RoundTripper) *ReverseProxy {
	return &ReverseProxy{proxy: &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(r *httputil.ProxyRequest) {
			be := r.In.Context().Value(backendKey{}).(*backend.Backend)
			r.SetURL(be.URL)
			r.Out.Host = r.In.Host
			r.SetXForwarded()
		},
		ErrorHandler: handleForwardError,
	}}
}

// Handler serves requests using the live balancer returned by lookup.
// A missing balancer or backend results in 503 without forwarding the request.
func (p *ReverseProxy) Handler(lookup func() balancer.Balancer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var be *backend.Backend
		if lb := lookup(); lb != nil {
			be = lb.Next()
		}

		if be == nil || be.URL == nil {
			http.Error(w, "No backends available", http.StatusServiceUnavailable)
			return
		}

		be.IncInFlight()
		defer be.DecInFlight()

		ctx := context.WithValue(r.Context(), backendKey{}, be)
		p.proxy.ServeHTTP(w, r.WithContext(ctx))
	})
}

func handleForwardError(w http.ResponseWriter, r *http.Request, err error) {
	switch r.Context().Err() {
	case context.Canceled:
		return // The client is gone; there is no response to write.
	case context.DeadlineExceeded:
		http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
		return
	}

	status := http.StatusInternalServerError
	var networkErr net.Error
	switch {
	case errors.As(err, &networkErr):
		status = http.StatusBadGateway
		if networkErr.Timeout() {
			status = http.StatusGatewayTimeout
		}
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		status = http.StatusBadGateway
	}

	if status != http.StatusInternalServerError {
		be := r.Context().Value(backendKey{}).(*backend.Backend)
		be.SetState(backend.StateOffline)
	}

	http.Error(w, http.StatusText(status), status)
}
