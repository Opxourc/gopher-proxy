package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Opxourc/gopher-proxy/internal/backend"
)

func main() {
	// Start in a gorountine since serving a server blocks execution
	go run_server(1, ":8081")
	go run_server(2, ":8082")

	// Port that the backend server is listening to
	server1, err := backend.NewBackend("http://localhost:8081")
	if err != nil {
		log.Fatal(err)
	}

	server2, err := backend.NewBackend("http://localhost:8082")
	if err != nil {
		log.Fatal(err)
	}

	pool := backend.BackendPool{}
	pool.AddBackend(server1)
	pool.AddBackend(server2)
	fmt.Printf("servers added to pool. %+v\n", pool)

	log.Println("reverse proxy listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", server1.ReverseProxy)) // Only the server1 proxy is being used for serving
}
