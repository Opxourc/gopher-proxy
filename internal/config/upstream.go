package config

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"go.yaml.in/yaml/v4"
)

type UpstreamConfigs []UpstreamConfig
type UpstreamConfig struct {
	Name      string             `yaml:"name"`
	Algorithm balancer.Algorithm `yaml:"algorithm"`
	Pool      PoolConfig         `yaml:"pool"`
}

type PoolConfig struct {
	Prober   ProberConfig   `yaml:"prober"`
	Backends BackendConfigs `yaml:"backends"`
}

type BackendConfigs []BackendConfig
type BackendConfig struct {
	ID     *uuid.UUID `yaml:"id"`
	URL    string     `yaml:"url"`
	Weight int        `yaml:"weight"`
}

type ProberConfig struct {
	Enabled          bool             `yaml:"enabled"`
	Interval         time.Duration    `yaml:"interval"`
	Timeout          time.Duration    `yaml:"timeout"`
	Method           string           `yaml:"method"`
	ExpectedStatuses map[int]struct{} `yaml:"expected_statuses"`
	FailureThreshold int              `yaml:"failure_threshold"`
	SuccessThreshold int              `yaml:"success_threshold"`
}

func (cfgs UpstreamConfigs) validate() error {
	if len(cfgs) == 0 {
		return fmt.Errorf("upstreams: must contain at least one upstream")
	}

	names := make(map[string]struct{}, len(cfgs))

	for i, up := range cfgs {
		name := strings.ToLower(strings.TrimSpace(up.Name))
		if name == "" {
			return fmt.Errorf("upstreams[%d].name: must not be blank", i)
		}

		if _, exists := names[name]; exists {
			return fmt.Errorf("upstreams[%d].name: duplicate name %q", i, up.Name)
		}

		names[name] = struct{}{}

		weighted := false
		switch up.Algorithm {
		case balancer.AlgoLeastConnectionsWeighted, balancer.AlgoRoundRobinWeighted:
			weighted = true
		case balancer.AlgoLeastConnections, balancer.AlgoRoundRobin, balancer.AlgoRandom:
		default:
			return fmt.Errorf("upstreams[%d].algorithm: unknown algorithm %q", i, up.Algorithm)
		}

		if err := up.Pool.Backends.validate(weighted); err != nil {
			return fmt.Errorf("upstreams[%d].pool.%w", i, err)
		}

		if err := up.Pool.Prober.validate(); err != nil {
			return fmt.Errorf("upstreams[%d].pool.prober.%w", i, err)
		}
	}

	return nil
}

func (be BackendConfigs) validate(weighted bool) error {
	if len(be) == 0 {
		return fmt.Errorf("backends: must contain at least one backend")
	}

	ids := make(map[uuid.UUID]struct{}, len(be))
	for i, backend := range be {
		if backend.ID != nil {
			if _, exists := ids[*backend.ID]; exists {
				return fmt.Errorf("backends[%d].id: duplicate ID %s", i, *backend.ID)
			}
			ids[*backend.ID] = struct{}{}
		}
		target, err := url.Parse(backend.URL)
		if err != nil || target.Hostname() == "" || (target.Scheme != "http" && target.Scheme != "https") {
			return fmt.Errorf("backends[%d].url: must be an absolute HTTP or HTTPS URL", i)
		}

		if port := target.Port(); port != "" {
			if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
				return fmt.Errorf("backends[%d].url: invalid port %q", i, port)
			}
		}

		if weighted && backend.Weight < 1 {
			return fmt.Errorf("backends[%d].weight: must be at least 1", i)
		}
	}

	return nil
}

func (h ProberConfig) validate() error {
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

	if _, err := http.NewRequest(h.Method, "/", nil); h.Method == "" || err != nil {
		return fmt.Errorf("method: must be a valid HTTP method")
	}
	if len(h.ExpectedStatuses) == 0 {
		return fmt.Errorf("expected_statuses: must contain at least one HTTP status")
	}

	for status := range h.ExpectedStatuses {
		if status < 200 || status > 599 {
			return fmt.Errorf("expected_statuses: status %d must be between 200 and 599", status)
		}
	}

	if h.FailureThreshold < 1 {
		return fmt.Errorf("failure_threshold: must be at least 1")
	}
	if h.SuccessThreshold < 1 {
		return fmt.Errorf("success_threshold: must be at least 1")
	}

	return nil
}

// UnmarshalYAML applies defaults to each upstream before decoding its overrides.
func (u *UpstreamConfig) UnmarshalYAML(node *yaml.Node) error {
	type upstream UpstreamConfig

	decoded := upstream{
		Algorithm: balancer.AlgoRoundRobinWeighted,
		Pool: PoolConfig{
			Prober: ProberConfig{
				Enabled:          true,
				Interval:         5 * time.Second,
				Timeout:          2 * time.Second,
				Method:           http.MethodGet,
				ExpectedStatuses: map[int]struct{}{http.StatusOK: {}},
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
