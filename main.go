package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	// Start in a gorountine since serving a server blocks execution
	go RunServer()

	// Port that the backend server is listening to
	target, err := url.Parse("http://localhost:8081")
	if err != nil {
		log.Fatal(err)
	}

	// All requests going to :8080 are forwarded to the :8081 (the server)
	proxy := httputil.NewSingleHostReverseProxy(target)

	log.Println("reverse proxy listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", proxy))
}
