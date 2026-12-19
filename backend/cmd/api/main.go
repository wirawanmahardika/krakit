package main

import (
	"log"

	"krakit-backend/internal/app"
	"krakit-backend/internal/platform/config"
	"krakit-backend/internal/platform/database"
	"krakit-backend/internal/platform/storage"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	blobStorage := storage.NewBlobStorage(cfg.AWSBucket, cfg.AWSEndpoint)
	server := app.New(cfg, db, blobStorage)

	log.Fatal(server.Listen(cfg.ServerAddr))
}
