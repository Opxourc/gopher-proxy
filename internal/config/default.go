package config

import (
	"net/http"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"go.yaml.in/yaml/v4"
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

// UnmarshalYAML applies defaults to each upstream before decoding its overrides.
func (u *UpstreamConfig) UnmarshalYAML(node *yaml.Node) error {
	type upstream UpstreamConfig
	decoded := upstream{
		Algorithm: balancer.AlgoRoundRobin,
		Pool: PoolConfig{
			HealthCheck: HealthConfig{
				Enabled:          true,
				Interval:         5 * time.Second,
				Timeout:          2 * time.Second,
				Path:             "/",
				Method:           http.MethodGet,
				ExpectedStatus:   http.StatusOK,
				FailureThreshold: 1,
				SuccessThreshold: 1,
			},
		},
	}
	if err := node.Load(&decoded, yaml.WithKnownFields()); err != nil {
		return err
	}
	*u = UpstreamConfig(decoded)
	return nil
}
