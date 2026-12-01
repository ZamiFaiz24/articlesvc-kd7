
package main

import (
	"log"
	"net/http"

	"articlesvc-kd7/internal/handler"
)

func main() {
	const addr = ":8080"

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)

	log.Printf("Article Service starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
