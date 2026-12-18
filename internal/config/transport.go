package config

import (
	"fmt"
	"time"
)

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

func (t TransportConfig) validate() error {
	// A negative transport.keep_alive disables TCP keep-alive.
	if err := validateDurations(
		durationField{"transport.dial_timeout", t.DialTimeout},
		durationField{"transport.tls_handshake_timeout", t.TLSHandshakeTimeout},
		durationField{"transport.response_header_timeout", t.ResponseHeaderTimeout},
		durationField{"transport.expect_continue_timeout", t.ExpectContinueTimeout},
		durationField{"transport.idle_conn_timeout", t.IdleConnTimeout},
	); err != nil {
		return err
	}

	for _, field := range []struct {
		name  string
		value int
	}{
		{"transport.max_idle_conns", t.MaxIdleConns},
		{"transport.max_idle_conns_per_host", t.MaxIdleConnsPerHost},
		{"transport.max_conns_per_host", t.MaxConnsPerHost},
	} {
		if field.value < 0 {
			return fmt.Errorf("%s: must not be negative", field.name)
		}
	}

	return nil
}
