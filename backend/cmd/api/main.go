package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"price-negotiation-app/backend/internal/agents"
	"price-negotiation-app/backend/internal/api"
	"price-negotiation-app/backend/internal/config"
	"price-negotiation-app/backend/internal/game"
	"price-negotiation-app/backend/internal/repository"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	repo := repository.NewGameRepository(db)
	engine := game.NewEngine(repo, agents.OllamaProvider{BaseURL: cfg.OllamaBaseURL, Model: cfg.OllamaModel})
	router := api.NewRouter(cfg, engine, repo)

	go func() {
		<-ctx.Done()
		time.Sleep(200 * time.Millisecond)
	}()

	slog.Info("starting api", "addr", cfg.APIAddr)
	if err := router.Run(cfg.APIAddr); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}
