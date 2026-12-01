
package main

import (
	"log"
	"net/http"

	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
	"articlesvc-kd7/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)

	addr := ":" + cfg.AppPort

	log.Printf("Article Service starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("HTTP server stopped: %v", err)
	}
}
