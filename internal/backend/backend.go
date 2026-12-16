package backend

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"uuid"
)

// Backend is some server application that handles forwarded requests from the reverse proxy.
// Responses from the server are sent back to the proxy after processing.
type Backend struct {
	ID             uuid.UUID
	URL            *url.URL
	ReverseProxy   *httputil.ReverseProxy
	Alive          atomic.Bool
	ActiveRequests atomic.Int64
	Weight         int
	CurrentWeight  int
}

// NewBackend creates a new backend
func NewBackend(rawURL string, transport http.RoundTripper) (*Backend, error) {
	url, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(url)
	backend := &Backend{
		ID:            uuid.New(),
		URL:           url,
		ReverseProxy:  proxy,
		Weight:        1,
		CurrentWeight: 0,
	}
	backend.Alive.Store(true)
	backend.ActiveRequests.Store(0)

	if transport != nil {
		proxy.Transport = transport
	}

	// Handle potential errors the proxy may encounter when forwarding requests to a backend.
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		switch r.Context().Err() {
		case context.Canceled:
			// Client is gone; no response to return.
			return
		case context.DeadlineExceeded:
			http.Error(w, http.StatusText(http.StatusGatewayTimeout), http.StatusGatewayTimeout)
			return
		}

		status := http.StatusInternalServerError
		var networkErr net.Error

		switch {
		case errors.As(err, &networkErr):
			backend.SetAlive(false)
			status = http.StatusBadGateway
			if networkErr.Timeout() {
				status = http.StatusGatewayTimeout
			}
		case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
			backend.SetAlive(false)
			status = http.StatusBadGateway
		}

		http.Error(w, http.StatusText(status), status)
	}

	return backend, nil
}

// IsActive returns whether the Backend is alive or not.
func (b *Backend) IsAlive() bool {
	return b.Alive.Load()
}

// SetAlive sets the Active bool for the Backend.
func (b *Backend) SetAlive(alive bool) {
	b.Alive.Store(alive)
}

// IncrementRequests increases the count of active requests by 1.
func (b *Backend) IncrementRequests() {
	b.ActiveRequests.Add(1)
}

// DecrementRequests decreases the count of active requests by 1.
// The active number of requests will never fall below 0.
func (b *Backend) DecrementRequests() {
	if b.GetActiveRequests()-1 < 0 {
		return
	}
	b.ActiveRequests.Add(-1)
}

// GetActiveRequests returns the current count of active requests for this backend.
func (b *Backend) GetActiveRequests() int64 {
	return b.ActiveRequests.Load()
}
