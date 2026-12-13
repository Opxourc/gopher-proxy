package config

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestDecodeDefaults(t *testing.T) {
	cfg := Default()
	decoder := yaml.NewDecoder(strings.NewReader(`
health:
  enabled: false
  timeout: 0s
backends:
  - url: http://localhost:8081
    weight: 1
  - url: http://localhost:8082
    weight: 2
`))
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	defaults := Default()
	if cfg.Proxy != defaults.Proxy || cfg.Balancer != defaults.Balancer ||
		cfg.Health.Interval != defaults.Health.Interval || cfg.Health.Path != defaults.Health.Path {
		t.Errorf("omitted fields did not keep their defaults: %+v", cfg)
	}
	if cfg.Health.Enabled || cfg.Health.Timeout != 0 {
		t.Errorf("explicit health settings were overwritten: %+v", cfg.Health)
	}
	if len(cfg.Backends) != 2 || cfg.Backends[0].Weight != 1 || cfg.Backends[1].Weight != 2 {
		t.Errorf("unexpected backend weights: %+v", cfg.Backends)
	}
}

func TestBackendKnownFieldChecks(t *testing.T) {
	cfg := Default()
	decoder := yaml.NewDecoder(strings.NewReader("backends: [{url: 'http://localhost:8081', wieght: 2}]"))
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err == nil || !strings.Contains(err.Error(), "wieght") {
		t.Fatalf("expected unknown backend field error, got %v", err)
	}
}

func TestExampleConfig(t *testing.T) {
	file, err := os.Open("../../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var cfg Config
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	want := Default()
	want.Backends = []BackendConfig{}
	if !reflect.DeepEqual(&cfg, want) {
		t.Errorf("example config = %+v, want defaults %+v", cfg, *want)
	}
	if err := cfg.Validate(); err == nil || !strings.HasPrefix(err.Error(), "backends:") {
		t.Fatalf("expected the empty backend list to be rejected, got %v", err)
	}
	cfg.Backends = BackendsConfig{{URL: "http://localhost:8081", Weight: 1}}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}
