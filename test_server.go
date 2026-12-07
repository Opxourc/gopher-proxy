package main

import (
	"fmt"
	"log"
	"net/http"
)

func RunServer() {
	http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Server responded. Proxy is working!")
	})

	log.Println("server listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
