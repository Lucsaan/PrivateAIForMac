package main

import (
	"fmt"
	"log"

	"memory-api/internal/api"
	"memory-api/internal/config"
	"memory-api/internal/db"
	"memory-api/internal/rag"
)

func main() {
	cfg, err := config.Load("configs/default.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	database, err := db.NewDatabase(cfg.Database.Path)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer database.Close()

	embedder := rag.NewClient(cfg.Embedding.Endpoint, cfg.Embedding.Model)

	server := api.NewServer(database, embedder)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("starting memory-api on %s", addr)
	if err := server.Router.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
