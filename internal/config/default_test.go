package config

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
)

func TestLoadUpstreamDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte(`
upstreams:
  - name: api
    pool:
      prober:
        enabled: false
        timeout: 0s
      backends:
        - url: http://localhost:8081
          weight: 1
  - name: assets
    algorithm: least_connections
    pool:
      backends:
        - url: http://localhost:8082
          weight: 2
`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	api, assets := cfg.Upstreams[0], cfg.Upstreams[1]
	health := api.Pool.Prober
	_, expectsOK := health.ExpectedStatuses[http.StatusOK]
	if cfg.Proxy != Default().Proxy || api.Algorithm != balancer.AlgoRoundRobinWeighted ||
		health.Interval != 5*time.Second || !expectsOK {
		t.Errorf("omitted fields did not keep their defaults: %+v", api)
	}
	if health.Enabled || health.Timeout != 0 || !assets.Pool.Prober.Enabled {
		t.Errorf("health settings leaked or explicit values were overwritten: api=%+v assets=%+v", health, assets.Pool.Prober)
	}
	if assets.Algorithm != balancer.AlgoLeastConnections || assets.Pool.Backends[0].Weight != 2 {
		t.Errorf("explicit upstream settings were overwritten: %+v", assets)
	}
}

func TestBackendKnownFieldChecks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte(`
upstreams:
  - name: api
    pool:
      backends: [{url: 'http://localhost:8081', wieght: 2}]
`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "wieght") {
		t.Fatalf("expected unknown backend field error, got %v", err)
	}
}
