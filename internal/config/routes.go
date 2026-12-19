package config

import (
	"fmt"
	"regexp"
	"strings"
)

var hostnameLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func (c *Config) validateRoutes() error {
	names := make(map[string]struct{}, len(c.Upstreams))
	for _, up := range c.Upstreams {
		names[strings.ToLower(strings.TrimSpace(up.Name))] = struct{}{}
	}

	hosts := make(map[string]struct{}, len(c.Routes))
	for host, upstream := range c.Routes {
		key := strings.ToLower(strings.TrimSuffix(host, "."))
		if !validRouteHostname(key) {
			return fmt.Errorf("routes: invalid hostname %q; use an exact hostname without a port", host)
		}
		if _, exists := hosts[key]; exists {
			return fmt.Errorf("routes: duplicate hostname %q", key)
		}
		hosts[key] = struct{}{}

		if _, exists := names[strings.ToLower(strings.TrimSpace(upstream))]; !exists {
			return fmt.Errorf("routes[%q]: unknown upstream %q", host, upstream)
		}
	}
	return nil
}

func validRouteHostname(host string) bool {
	if len(host) > 253 {
		return false
	}
	for label := range strings.SplitSeq(host, ".") {
		if !hostnameLabel.MatchString(label) {
			return false
		}
	}
	return true
}
