package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func run_server(number int, port string) {
	// Using default mux will cause an error since /api route can be created more than once, causing a panic
	mux := http.NewServeMux()

	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Server responded. Proxy is working!")
	})

	log.Println("server" + strconv.Itoa(number) + " listening on " + port)
	log.Fatal(http.ListenAndServe(port, mux))
}
