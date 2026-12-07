package backend

import (
	"net/http/httputil"
	"net/url"
)

// Backend is a server that handles forwarded requests from the reverse proxy
// and returns responses for the proxy to use.
type Backend struct {
	URL          *url.URL
	ReverseProxy *httputil.ReverseProxy
}

func NewBackend(rawURL string) (*Backend, error) {
	url, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(url)
	return &Backend{
		URL:          url,
		ReverseProxy: proxy,
	}, nil
}
