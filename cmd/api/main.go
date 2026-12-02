package main

import (
	"log"
	"net/http"
	"time"

	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/database"
	"articlesvc-kd7/internal/handler"
	"articlesvc-kd7/internal/repository"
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

	articleRepo := repository.NewArticleRepository(db)
	articleHandler := handler.NewArticleHandler(articleRepo)

	mux.HandleFunc("GET /articles", articleHandler.List)
	mux.HandleFunc("POST /articles", articleHandler.Create)
	mux.HandleFunc("GET /health", handler.Health)

	addr := ":" + cfg.AppPort

	log.Printf("Article Service starting on %s", addr)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}
