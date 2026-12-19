package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"krakit-backend/internal/config"
	"krakit-backend/internal/platform/database"
	"krakit-backend/internal/platform/storage"
	"krakit-backend/internal/server"
)

func main() {
	cfg := config.Load()
	if err := cfg.ValidateForAPI(); err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	db, err := database.NewPostgres(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	defer sqlDB.Close()

	blobStorage := storage.NewBlobStorage(cfg.AWSBucket, cfg.AWSEndpoint)
	defer blobStorage.Close()

	srv, err := server.New(cfg, db, blobStorage)
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Listen(cfg.ServerAddr); err != nil {
			log.Printf("server stopped: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
