package backend

import (
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Backend is a server that handles forwarded requests from the reverse proxy
// and returns responses for the proxy to use.
type Backend struct {
	URL          *url.URL
	ReverseProxy *httputil.ReverseProxy
	Alive        atomic.Bool
}

func NewBackend(rawURL string) (*Backend, error) {
	url, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(url)
	backend := &Backend{
		URL:          url,
		ReverseProxy: proxy,
	}
	backend.Alive.Store(true)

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
