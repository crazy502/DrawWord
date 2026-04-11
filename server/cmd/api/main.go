package main

import (
	"log"

	"drawword/server/internal/card"
	"drawword/server/internal/config"
	"drawword/server/internal/db"
	"drawword/server/internal/review"
	"drawword/server/internal/router"
	"drawword/server/internal/wordbook"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	database, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(database, "migrations"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	cardRepo := card.NewRepository(database)
	cardService := card.NewService(cardRepo, cfg.Location)
	cardHandler := card.NewHandler(cardService)

	wordbookService, err := wordbook.NewService(cardRepo, "data/wordbooks")
	if err != nil {
		log.Fatalf("init wordbook service: %v", err)
	}
	wordbookHandler := wordbook.NewHandler(wordbookService)

	reviewRepo := review.NewRepository(database)
	reviewService := review.NewService(reviewRepo, cfg.Location)
	reviewHandler := review.NewHandler(reviewService)

	engine := router.New(cardHandler, reviewHandler, wordbookHandler)
	if err := engine.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
