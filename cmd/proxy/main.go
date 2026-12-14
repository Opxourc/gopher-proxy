package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/config"
	"github.com/Opxourc/gopher-proxy/internal/health"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
	"go.yaml.in/yaml/v4"
)

func main() {
	// Configuration file to setup the proxy.
	file, err := os.Open("config.yaml")
	if err != nil {
		log.Fatalf("error opening config file: %v", err)
	}
	defer file.Close()

	yamlDecoder := yaml.NewDecoder(file)
	yamlDecoder.KnownFields(true)

	cfg := config.Default()
	if err := yamlDecoder.Decode(&cfg); err != nil {
		log.Fatalf("error decoding YAML: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("error validating config: %v", err)
	}

	// Configure the cloned transport here before sharing it across backends.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 10
	transport.MaxConnsPerHost = 100
	transport.IdleConnTimeout = 90 * time.Second
	transport.TLSHandshakeTimeout = 5 * time.Second
	transport.ResponseHeaderTimeout = 10 * time.Second

	pool := &backend.BackendPool{}
	for i, configBackend := range cfg.Backends {
		backend, err := backend.NewBackend(configBackend.URL, transport)
		if err != nil {
			log.Fatalf("unable to create backend %d: %v", i, err)
		}
		backend.Weight = configBackend.Weight
		pool.AddBackend(backend)
	}

	balancer, err := balancer.NewBalancer(cfg.Balancer.Algorithm, pool)
	if err != nil {
		log.Fatalf("failed to create balancer: %v", err)
	}

	if cfg.Health.Enabled {
		checker := health.HealthChecker{
			Pool:     pool,
			Interval: cfg.Health.Interval,
			Path:     cfg.Health.Path,
			Client:   &http.Client{Timeout: cfg.Health.Timeout},
		}
		go checker.Start()
	}

	server := &http.Server{
		Addr:              cfg.Proxy.Address,
		Handler:           &proxy.Handler{Balancer: balancer},
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("proxy listening on %s\n", cfg.Proxy.Address)
	log.Fatal(server.ListenAndServe())
}
