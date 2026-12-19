package config

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestValidateRoutes(t *testing.T) {
	for _, tt := range []struct {
		name   string
		routes string
		want   string
	}{
		{"valid", "{api.example: ' API ', '127.0.0.1': api}", ""},
		{"unknown upstream", "{api.example: missing}", "unknown upstream"},
		{"duplicate hostname", "{api.example: api, 'API.EXAMPLE.': api}", "duplicate hostname"},
		{"port", "{'api.example:8080': api}", "invalid hostname"},
		{"wildcard", "{'*.example': api}", "invalid hostname"},
		{"blank hostname", "{'': api}", "invalid hostname"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			data := []byte("upstreams: [{name: api, pool: {backends: [{url: 'http://localhost:8081', weight: 1}]}}]\nroutes: " + tt.routes)
			if err := yaml.Unmarshal(data, cfg); err != nil {
				t.Fatal(err)
			}
			err := cfg.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("validation error = %v, want %q", err, tt.want)
			}
		})
	}
}
