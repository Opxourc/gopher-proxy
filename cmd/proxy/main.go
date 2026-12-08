package main

import (
	"log"
	"net/http"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

func main() {
	pool := &backend.BackendPool{}
	log.Println("reverse proxy listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", pool))
}
