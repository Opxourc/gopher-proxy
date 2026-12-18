package config

import "fmt"

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func (l LoggingConfig) validate() error {
	switch l.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("logging.level: must be debug, info, warn, or error")
	}

	switch l.Format {
	case "text", "json":
	default:
		return fmt.Errorf("logging.format: must be text or json")
	}
	return nil
}
