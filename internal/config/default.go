package config

import (
	"net/http"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

// Default returns the starting configuration for decoding YAML. Decoding into
// it preserves defaults for omitted fields without replacing explicit values.
func Default() *Config {
	return &Config{
		Proxy: ProxyConfig{
			Address:           ":8080",
			ReadTimeout:       30 * time.Second,
			ReadHeaderTimeout: 5 * time.Second,
			WriteTimeout:      0,
			IdleTimeout:       120 * time.Second,
			MaxHeaderBytes:    1 << 20, // 1 MB
			ShutdownTimeout:   30 * time.Second,
		},
		Balancer: BalancerConfig{
			Algorithm: balancer.AlgoRoundRobin,
		},
		Health: HealthConfig{
			Enabled:          true,
			Interval:         5 * time.Second,
			Timeout:          2 * time.Second,
			Path:             "/",
			Method:           http.MethodGet,
			ExpectedStatus:   http.StatusOK,
			FailureThreshold: 1,
			SuccessThreshold: 1,
		},
		Transport: TransportConfig{
			DialTimeout:           5 * time.Second,
			KeepAlive:             30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			ExpectContinueTimeout: time.Second,
			IdleConnTimeout:       90 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   32,
			MaxConnsPerHost:       0,
			ForceAttemptHTTP2:     true,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
	}
}
