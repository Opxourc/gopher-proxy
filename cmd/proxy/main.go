package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/balancer"
	"github.com/Opxourc/gopher-proxy/internal/config"
	"github.com/Opxourc/gopher-proxy/internal/gateway"
	"github.com/Opxourc/gopher-proxy/internal/health"
	"github.com/Opxourc/gopher-proxy/internal/proxy"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		log.Fatal(err)
	}

	transport := proxy.NewTransport(cfg)
	gw := gateway.NewGateway(transport, cfg.Routes)

	for _, up := range cfg.Upstreams {
		var backends []*backend.Backend

		for _, b := range up.Pool.Backends {
			be, err := backend.NewBackend(b.URL, b.Weight)
			if err != nil {
				log.Fatalf("cannot create backend for %s: %v", up.Name, err)
			}
			if b.ID != nil {
				be.ID = *b.ID
			}
			backends = append(backends, be)
		}

		pool := backend.NewPool(backends)
		pro := health.NewProber(up.Pool.Prober, pool)

		lb, err := balancer.NewBalancer(up.Algorithm, pool)
		if err != nil {
			log.Fatalf("failed to create balancer for %s", up.Name)
		}

		if err := gw.Register(up.Name, lb, &pro, pool); err != nil {
			log.Fatal(err)
		}
	}

	server := &http.Server{
		Addr:              cfg.Proxy.Address,
		Handler:           &gw,
		ReadTimeout:       cfg.Proxy.ReadTimeout,
		ReadHeaderTimeout: cfg.Proxy.ReadHeaderTimeout,
		WriteTimeout:      cfg.Proxy.WriteTimeout,
		IdleTimeout:       cfg.Proxy.IdleTimeout,
		MaxHeaderBytes:    cfg.Proxy.MaxHeaderBytes,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		if cfg.TLS.Enabled {
			log.Printf("proxy serving HTTPS on %s", server.Addr)
			serverErr <- server.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile)
			return
		}
		log.Printf("proxy serving HTTP on %s", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Proxy.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("proxy shutdown: %v", err)
		}
	}
}
