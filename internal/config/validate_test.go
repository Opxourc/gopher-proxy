package config

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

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
