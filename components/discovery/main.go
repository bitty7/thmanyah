package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"thmanyah/components/discovery/http"
	"thmanyah/shared/config"
)

func main() {
	if err := godotenv.Load(); err != nil {
	}

	cfg, err := config.Load()
	if err != nil {
		os.Exit(1)
	}

	cfg.Server.Port = 8081

	server, err := http.NewServer(cfg)
	if err != nil {
		os.Exit(1)
	}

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
