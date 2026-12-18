package config

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

type ProxyConfig struct {
	Address           string        `yaml:"address"`
	ReadTimeout       time.Duration `yaml:"read_timeout"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout"`
	WriteTimeout      time.Duration `yaml:"write_timeout"`
	IdleTimeout       time.Duration `yaml:"idle_timeout"`
	MaxHeaderBytes    int           `yaml:"max_header_bytes"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
}

func (p ProxyConfig) validate() error {
	_, port, err := net.SplitHostPort(p.Address)
	if err != nil {
		return fmt.Errorf("proxy.address: %w", err)
	}

	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return fmt.Errorf("proxy.address: invalid port %q", port)
	}

	if err := validateDurations(
		durationField{"proxy.read_timeout", p.ReadTimeout},
		durationField{"proxy.read_header_timeout", p.ReadHeaderTimeout},
		durationField{"proxy.write_timeout", p.WriteTimeout},
		durationField{"proxy.idle_timeout", p.IdleTimeout},
		durationField{"proxy.shutdown_timeout", p.ShutdownTimeout},
	); err != nil {
		return err
	}

	if p.MaxHeaderBytes < 0 {
		return fmt.Errorf("proxy.max_header_bytes: must not be negative")
	}

	return nil
}
