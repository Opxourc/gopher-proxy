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
			if err := yaml.Unmarshal([]byte("backends: ["+backend+"]"), cfg); err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "backends[0].weight") {
				t.Fatalf("expected backend weight error, got %v", err)
			}
		})
	}
}
