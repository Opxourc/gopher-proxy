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
	Proxy     ProxyConfig       `yaml:"proxy"`
	Routes    map[string]string `yaml:"routes"`
	Upstreams UpstreamConfigs   `yaml:"upstreams"`
	Transport TransportConfig   `yaml:"transport"`
	TLS       TLSConfig         `yaml:"tls"`
}

type TLSConfig struct {
	Enabled  bool   `yaml:"enabled"`
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
}

func (t TLSConfig) validate() error {
	if !t.Enabled {
		return nil
	}
	if strings.TrimSpace(t.CertFile) == "" {
		return errors.New("tls.cert_file: required when TLS is enabled")
	}
	if strings.TrimSpace(t.KeyFile) == "" {
		return errors.New("tls.key_file: required when TLS is enabled")
	}
	return nil
}

// Validate checks whether the configuration can be used by the proxy.
func (c *Config) Validate() error {
	for _, validate := range []func() error{
		c.Proxy.validate,
		c.Upstreams.validate,
		c.validateRoutes,
		c.Transport.validate,
		c.TLS.validate,
	} {
		if err := validate(); err != nil {
			return err
		}
	}
	return nil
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

type durationField struct {
	name  string
	value time.Duration
}

func validateDurations(fields ...durationField) error {
	for _, f := range fields {
		if f.value < 0 {
			return fmt.Errorf("%s: must not be negative", f.name)
		}
	}

	return nil
}
