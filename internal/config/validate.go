package config

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

// Validate checks whether the configuration can be used by the proxy.
func (c *Config) Validate() error {
	for _, validate := range []func() error{
		c.Proxy.validate,
		c.Upstreams.validate,
		c.Transport.validate,
		c.Logging.validate,
		c.TLS.validate,
		c.Metrics.validate,
	} {
		if err := validate(); err != nil {
			return err
		}
	}
	return nil
}

func (p ProxyConfig) validate() error {
	_, port, err := net.SplitHostPort(p.Address)
	if err != nil {
		return fmt.Errorf("proxy.address: %w", err)
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("proxy.address: invalid port %q", port)
	}

	if err := validateDurations(
		durationField{"proxy.read_timeout", p.ReadTimeout},
		durationField{"proxy.read_header_timeout", p.ReadHeaderTimeout},
		durationField{"proxy.write_timeout", p.WriteTimeout},
		durationField{"proxy.idle_timeout", p.IdleTimeout},
		durationField{"proxy.shutdown_timeout", p.ShutdownTimeout},
	); err != nil {
		return err
	}
	if p.MaxHeaderBytes < 0 {
		return fmt.Errorf("proxy.max_header_bytes: must not be negative")
	}
	return nil
}

func (up UpstreamConfigs) validate() error {
	if len(up) == 0 {
		return fmt.Errorf("upstreams: must contain at least one upstream")
	}
	names := make(map[string]struct{}, len(up))
	for i, upstream := range up {
		if strings.TrimSpace(upstream.Name) == "" {
			return fmt.Errorf("upstreams[%d].name: must not be blank", i)
		}
		if _, exists := names[upstream.Name]; exists {
			return fmt.Errorf("upstreams[%d].name: duplicate name %q", i, upstream.Name)
		}
		names[upstream.Name] = struct{}{}

		switch upstream.Algorithm {
		case balancer.AlgoLeastConnections, balancer.AlgoRoundRobin:
		default:
			return fmt.Errorf("upstreams[%d].algorithm: unknown algorithm %q", i, upstream.Algorithm)
		}

		if err := upstream.Pool.Backends.validate(); err != nil {
			return fmt.Errorf("upstreams[%d].pool.%w", i, err)
		}
		if err := upstream.Pool.HealthCheck.validate(); err != nil {
			return fmt.Errorf("upstreams[%d].pool.health_check.%w", i, err)
		}
	}
	return nil
}

func (be BackendConfigs) validate() error {
	if len(be) == 0 {
		return fmt.Errorf("backends: must contain at least one backend")
	}
	for i, backend := range be {
		target, err := url.Parse(backend.URL)
		if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") {
			return fmt.Errorf("backends[%d].url: must be an absolute HTTP or HTTPS URL", i)
		}
		if port := target.Port(); port != "" {
			if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
				return fmt.Errorf("backends[%d].url: invalid port %q", i, port)
			}
		}
		if backend.Weight < 1 {
			return fmt.Errorf("backends[%d].weight: must be at least 1", i)
		}
	}
	return nil
}

func (t TransportConfig) validate() error {
	// A negative transport.keep_alive disables TCP keep-alive.
	if err := validateDurations(
		durationField{"transport.dial_timeout", t.DialTimeout},
		durationField{"transport.tls_handshake_timeout", t.TLSHandshakeTimeout},
		durationField{"transport.response_header_timeout", t.ResponseHeaderTimeout},
		durationField{"transport.expect_continue_timeout", t.ExpectContinueTimeout},
		durationField{"transport.idle_conn_timeout", t.IdleConnTimeout},
	); err != nil {
		return err
	}

	for _, field := range []struct {
		name  string
		value int
	}{
		{"transport.max_idle_conns", t.MaxIdleConns},
		{"transport.max_idle_conns_per_host", t.MaxIdleConnsPerHost},
		{"transport.max_conns_per_host", t.MaxConnsPerHost},
	} {
		if field.value < 0 {
			return fmt.Errorf("%s: must not be negative", field.name)
		}
	}
	return nil
}

func (l LoggingConfig) validate() error {
	switch l.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("logging.level: must be debug, info, warn, or error")
	}
	switch l.Format {
	case "text", "json":
	default:
		return fmt.Errorf("logging.format: must be text or json")
	}
	return nil
}

func (h HealthConfig) validate() error {
	if err := validateDurations(
		durationField{"interval", h.Interval},
		durationField{"timeout", h.Timeout},
	); err != nil {
		return err
	}
	if !h.Enabled {
		return nil
	}
	if h.Interval <= 0 {
		return fmt.Errorf("interval: must be positive when enabled")
	}
	if h.Timeout <= 0 {
		return fmt.Errorf("timeout: must be positive when enabled")
	}
	if !strings.HasPrefix(h.Path, "/") || strings.HasPrefix(h.Path, "//") || strings.ContainsAny(h.Path, " #") {
		return fmt.Errorf("path: must be an absolute request path")
	}
	if _, err := url.ParseRequestURI(h.Path); err != nil {
		return fmt.Errorf("path: %w", err)
	}
	if _, err := http.NewRequest(h.Method, "/", nil); h.Method == "" || err != nil {
		return fmt.Errorf("method: must be a valid HTTP method")
	}
	if h.ExpectedStatus < 200 || h.ExpectedStatus > 599 {
		return fmt.Errorf("expected_status: must be between 200 and 599")
	}
	if h.FailureThreshold < 1 {
		return fmt.Errorf("failure_threshold: must be at least 1")
	}
	if h.SuccessThreshold < 1 {
		return fmt.Errorf("success_threshold: must be at least 1")
	}
	return nil
}

// TLS and metrics currently contain only enable flags; either value is valid.
func (TLSConfig) validate() error     { return nil }
func (MetricsConfig) validate() error { return nil }

type durationField struct {
	name  string
	value time.Duration
}

func validateDurations(fields ...durationField) error {
	for _, field := range fields {
		if field.value < 0 {
			return fmt.Errorf("%s: must not be negative", field.name)
		}
	}
	return nil
}
