package proxy_test

import (
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/config"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
)

func TestNewTransportAppliesResponseTimeouts(t *testing.T) {
	cfg := config.Default()
	cfg.Transport.ResponseHeaderTimeout = 7 * time.Second
	cfg.Transport.ExpectContinueTimeout = 0
	transport := proxy.NewTransport(cfg)
	if got := transport.ResponseHeaderTimeout; got != cfg.Transport.ResponseHeaderTimeout {
		t.Errorf("response header timeout = %v, want %v", got, cfg.Transport.ResponseHeaderTimeout)
	}
	if got := transport.ExpectContinueTimeout; got != 0 {
		t.Errorf("expect-continue timeout = %v, want 0", got)
	}
}
