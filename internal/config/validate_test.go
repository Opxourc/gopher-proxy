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
		{"TLS without certificate", func(c *Config) { c.TLS.Enabled = true }, "tls.cert_file"},
		{"TLS without key", func(c *Config) {
			c.TLS = TLSConfig{Enabled: true, CertFile: "cert.pem"}
		}, "tls.key_file"},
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

func TestValidateWeightlessAlgorithmsWithOmittedWeight(t *testing.T) {
	for _, algorithm := range []string{"round_robin", "least_connections", "random"} {
		t.Run(algorithm, func(t *testing.T) {
			cfg := Default()
			data := []byte("upstreams: [{name: api, algorithm: " + algorithm +
				", pool: {backends: [{url: 'http://localhost:8081'}]}}]")
			if err := yaml.Unmarshal(data, cfg); err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err != nil {
				t.Fatalf("expected omitted weight to be accepted, got %v", err)
			}
		})
	}
}

func TestValidateDuplicateUpstreamNames(t *testing.T) {
	cfg := Default()
	data := []byte(`
upstreams:
  - name: API
    pool:
      backends: [{url: 'http://localhost:8081', weight: 1}]
  - name: ' api '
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

func TestBackendIDs(t *testing.T) {
	const id = "7c87e101-4361-4281-b8c7-5e1fc441287f"
	cfg := Default()
	data := []byte(`
upstreams:
  - name: api
    pool:
      backends:
        - {id: ` + id + `, url: 'http://localhost:8081', weight: 1}
        - {url: 'http://localhost:8082', weight: 1}
`)
	if err := yaml.Unmarshal(data, cfg); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	backends := cfg.Upstreams[0].Pool.Backends
	if backends[0].ID == nil || backends[0].ID.String() != id || backends[1].ID != nil {
		t.Fatalf("unexpected backend IDs: %v, %v", backends[0].ID, backends[1].ID)
	}

	backends[1].ID = backends[0].ID
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "backends[1].id") {
		t.Fatalf("expected duplicate backend ID error, got %v", err)
	}
}
