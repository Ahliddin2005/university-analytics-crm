package main

import (
	"log"

	"university-analytics/internal/config"
	"university-analytics/internal/db"
	"university-analytics/internal/http"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer database.Close()

	server := http.NewServer(database, cfg)
	addr := ":" + cfg.ServerPort
	log.Printf("Server running on %s", addr)
	if err := server.Router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
