package config

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestValidateRootSections(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Config)
		want   string
	}{
		{"proxy", func(c *Config) { c.Proxy.ReadTimeout = -1 }, "proxy.read_timeout"},
		{"upstreams", func(c *Config) { c.Upstreams = nil }, "upstreams"},
		{"transport", func(c *Config) { c.Transport.DialTimeout = -1 }, "transport.dial_timeout"},
		{"logging", func(c *Config) { c.Logging.Level = "invalid" }, "logging.level"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()

			if err := yaml.Unmarshal([]byte(
				"upstreams: [{name: api, pool: {backends: [{url: 'http://localhost:8081', weight: 1}]}}]",
			), cfg); err != nil {
				t.Fatal(err)
			}

			if err := cfg.Validate(); err != nil {
				t.Fatalf("expected valid starting config, got %v", err)
			}

			tt.change(cfg)

			if err := cfg.Validate(); err == nil || !strings.HasPrefix(err.Error(), tt.want+":") {
				t.Fatalf("expected validation error for %s, got %v", tt.want, err)
			}
		})
	}
}

func TestValidateBackendWeights(t *testing.T) {
	for _, backend := range []string{
		"{url: 'http://localhost:8081'}",
		"{url: 'http://localhost:8081', weight: 0}",
		"{url: 'http://localhost:8081', weight: -1}",
	} {
		t.Run(backend, func(t *testing.T) {
			cfg := Default()

			if err := yaml.Unmarshal([]byte("upstreams: [{name: api, pool: {backends: ["+backend+"]}}]"), cfg); err != nil {
				t.Fatal(err)
			}

			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "upstreams[0].pool.backends[0].weight") {
				t.Fatalf("expected backend weight error, got %v", err)
			}
		})
	}
}

func TestValidateDuplicateUpstreamNames(t *testing.T) {
	cfg := Default()
	data := []byte(`
upstreams:
  - name: api
    pool:
      backends: [{url: 'http://localhost:8081', weight: 1}]
  - name: api
    pool:
      backends: [{url: 'http://localhost:8082', weight: 1}]
`)

	if err := yaml.Unmarshal(data, cfg); err != nil {
		t.Fatal(err)
	}

	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "upstreams[1].name") {
		t.Fatalf("expected duplicate upstream name error, got %v", err)
	}
}
