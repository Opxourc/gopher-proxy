package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// Config is the required configuration of the proxy.
// It specifiies how the proxy and its features should work and their constraints.
//
// A default configuration is provided by calling Default() and should be used as a starting configuration.
// User modified configurations, which should be defined in a seperate file, will overwrite these default values.
//
// Even though these values are overwritten, they should always be verified with the Validate()
// method so it doesn't contain invalid values.
type Config struct {
	Proxy     ProxyConfig     `yaml:"proxy"`
	Upstreams UpstreamConfigs `yaml:"upstreams"`
	Transport TransportConfig `yaml:"transport"`
	Logging   LoggingConfig   `yaml:"logging"`
	TLS       TLSConfig       `yaml:"tls"`
	Metrics   MetricsConfig   `yaml:"metrics"`
}

type UpstreamConfigs []UpstreamConfig
type UpstreamConfig struct {
	Name      string     `yaml:"name"`
	Algorithm string     `yaml:"algorithm"`
	Pool      PoolConfig `yaml:"pool"`
}

type PoolConfig struct {
	HealthCheck HealthConfig   `yaml:"health_check"`
	Backends    BackendConfigs `yaml:"backends"`
}

type BackendConfigs []BackendConfig
type BackendConfig struct {
	ID     string `yaml:"id"`
	URL    string `yaml:"url"`
	Weight int    `yaml:"weight"`
}

type ProxyConfig struct {
	Address           string        `yaml:"address"`
	ReadTimeout       time.Duration `yaml:"read_timeout"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout"`
	WriteTimeout      time.Duration `yaml:"write_timeout"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"`
	MaxHeaderBytes    int           `yaml:"max_header_bytes"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
}

type HealthConfig struct {
	Enabled          bool          `yaml:"enabled"`
	Interval         time.Duration `yaml:"interval"`
	Timeout          time.Duration `yaml:"timeout"`
	Path             string        `yaml:"path"`
	Method           string        `yaml:"method"`
	ExpectedStatus   int           `yaml:"expected_status"`
	FailureThreshold int           `yaml:"failure_threshold"`
	SuccessThreshold int           `yaml:"success_threshold"`
}

type TransportConfig struct {
	DialTimeout           time.Duration `yaml:"dial_timeout"`
	KeepAlive             time.Duration `yaml:"keep_alive"`
	TLSHandshakeTimeout   time.Duration `yaml:"tls_handshake_timeout"`
	ResponseHeaderTimeout time.Duration `yaml:"response_header_timeout"`
	ExpectContinueTimeout time.Duration `yaml:"expect_continue_timeout"`
	IdleConnTimeout       time.Duration `yaml:"idle_conn_timeout"`
	MaxIdleConns          int           `yaml:"max_idle_conns"`
	MaxIdleConnsPerHost   int           `yaml:"max_idle_conns_per_host"`
	MaxConnsPerHost       int           `yaml:"max_conns_per_host"`
	ForceAttemptHTTP2     bool          `yaml:"force_attempt_http2"`
	DisableKeepAlives     bool          `yaml:"disable_keep_alives"`
	DisableCompression    bool          `yaml:"disable_compression"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type TLSConfig struct {
	Enabled bool `yaml:"enabled"`
}

type MetricsConfig struct {
	Enabled bool `yaml:"enabled"`
}

// Load initializes a new Config with default values, optionally overriding
// them with values from a YAML configuration file.
//
// If customPath is non-empty, Load uses the configuration file at the
// specified path. Otherwise, Load searches the project root for a file
// named config.yaml or config.yml.
//
// Fields defined in the configuration file override their corresponding
// default values, while unspecified fields retain their defaults.
//
// If customPath is empty and no configuration file is found in the project
// root, Load returns a Config populated entirely with default values.
func Load(customPath string) (*Config, error) {
	cfg := Default()
	paths := []string{
		"config.yaml",
		"config.yml",
	}

	if customPath != "" {
		switch strings.ToLower(filepath.Ext(customPath)) {
		case ".yaml", ".yml":
		default:
			return nil, fmt.Errorf("config path env variable must have a .yaml or .yml extension: %q", customPath)
		}
		paths = []string{customPath}
	}

	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			if customPath == "" && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("open config file %q: %w", path, err)
		}
		defer file.Close()

		decoder := yaml.NewDecoder(file)
		decoder.KnownFields(true)

		if err := decoder.Decode(cfg); err != nil {
			return nil, fmt.Errorf("decode config file %q: %w", path, err)
		}
		if err := cfg.Validate(); err != nil {
			return nil, fmt.Errorf("validate config file %q: %w", path, err)
		}

		return cfg, nil
	}

	return cfg, nil
}
