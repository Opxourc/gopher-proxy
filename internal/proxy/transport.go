package proxy

import (
	"net"
	"net/http"

	"github.com/Opxourc/gopher-proxy/internal/config"
)

// NewTransport creates the shared outbound transport for the reverse proxy.
func NewTransport(cfg *config.Config) *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	tcfg := cfg.Transport

	dialer := net.Dialer{Timeout: tcfg.DialTimeout, KeepAlive: tcfg.KeepAlive}
	t.DialContext = dialer.DialContext
	t.TLSHandshakeTimeout = tcfg.TLSHandshakeTimeout
	t.ResponseHeaderTimeout = tcfg.ResponseHeaderTimeout
	t.ExpectContinueTimeout = tcfg.ExpectContinueTimeout
	t.IdleConnTimeout = tcfg.IdleConnTimeout
	t.MaxIdleConns = tcfg.MaxIdleConns
	t.MaxIdleConnsPerHost = tcfg.MaxIdleConnsPerHost
	t.MaxConnsPerHost = tcfg.MaxConnsPerHost
	t.ForceAttemptHTTP2 = tcfg.ForceAttemptHTTP2
	t.DisableKeepAlives = tcfg.DisableKeepAlives
	t.DisableCompression = tcfg.DisableCompression

	return t
}
