package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Opxourc/gopher-proxy/internal/backend"
	"github.com/Opxourc/gopher-proxy/internal/health"
)

func main() {
	pool := &backend.BackendPool{}
	client := &http.Client{Timeout: time.Second * 5}

	healthChecker := health.HealthChecker{
		Pool:     pool,
		Interval: time.Second * 10,
		Client:   client,
	}
	go healthChecker.Start()

	log.Println("reverse proxy listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", pool))
}
