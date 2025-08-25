package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"thmanyah/components/cms/http"
	"thmanyah/components/cms/services"
	"thmanyah/infrastructure/adapters/repo"
	"thmanyah/infrastructure/adapters/sources"
	"thmanyah/infrastructure/database"
	"thmanyah/shared/config"
)

func main() {
	if err := godotenv.Load(); err != nil {
	}

	cfg, err := config.Load()
	if err != nil {
		os.Exit(1)
	}

	cfg.Server.Port = 8080

	dbConn, err := database.NewConnection(cfg)
	if err != nil {
		os.Exit(1)
	}

	repoFactory := repo.NewRepositoryFactory(dbConn.GetDB())

	youtubeAdapter := sources.NewYouTubeAdapter(
		cfg.YouTube.APIKey,
		cfg.YouTube.ChannelID,
		cfg.YouTube.MaxResults,
	)

	contentService := services.NewContentService(
		repoFactory.ContentReferenceRepo,
		repoFactory.ContentAggregateRepo,
	)
	importService := services.NewImportService(
		repoFactory.ContentReferenceRepo,
		repoFactory.ContentAggregateRepo,
		youtubeAdapter,
	)

	server := http.NewServer(cfg, contentService, importService)

	go func() {
		if err := server.Start(); err != nil {
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		os.Exit(1)
	}
}
