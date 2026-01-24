package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Register a handler function for the "/" route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, Boot.dev!")
	})

	// Start the HTTP server on port 8080
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	if err := http.ListenAndServe(port, http.FileServer(http.Dir("."))); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
