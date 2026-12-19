package proxy

import (
	"net/http"

	"github.com/Opxourc/gopher-proxy/internal/config"
)

// NewTransport creates the shared outbound transport for the reverse proxy.
func NewTransport(cfg *config.Config) *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	tcfg := cfg.Transport

	t.TLSHandshakeTimeout = tcfg.TLSHandshakeTimeout
	t.IdleConnTimeout = tcfg.IdleConnTimeout
	t.MaxIdleConns = tcfg.MaxIdleConns
	t.MaxIdleConnsPerHost = tcfg.MaxIdleConnsPerHost
	t.MaxConnsPerHost = tcfg.MaxConnsPerHost
	t.ForceAttemptHTTP2 = tcfg.ForceAttemptHTTP2
	t.DisableKeepAlives = tcfg.DisableKeepAlives
	t.DisableCompression = tcfg.DisableCompression

	return t
}
