package main

import (
	"cloud-drive/internal/config"
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"cloud-drive/internal/repository"
	"cloud-drive/internal/router"
	"cloud-drive/internal/storage"
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

func main() {
	// load the env file
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.DriveStorage.IsTempDir {
		defer os.RemoveAll(cfg.DriveStorage.Dir)
		fmt.Printf("Using ephemeral drive temp storage: %s (auto-deleted on exit)\n", cfg.DriveStorage.Dir)
	} else {
		fmt.Printf("Using persistent drive storage: %s\n", cfg.DriveStorage.Dir)
	}

	if cfg.GalleryStorage.IsTempDir {
		defer os.RemoveAll(cfg.GalleryStorage.Dir)
		fmt.Printf("Using ephemeral gallery temp storage: %s (auto-deleted on exit)\n", cfg.GalleryStorage.Dir)
	} else {
		fmt.Printf("Using persistent gallery storage: %s\n", cfg.GalleryStorage.Dir)
	}

	// init SQLite database and apply schema
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(schemaSQL); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// new the storages
	driveStore, err := storage.NewLocalStorage(cfg.DriveStorage.Dir)
	if err != nil {
		log.Fatalf("Failed to initialize drive storage: %v", err)
	}

	galleryStore, err := storage.NewLocalStorage(cfg.GalleryStorage.Dir)
	if err != nil {
		log.Fatalf("Failed to initialize gallery storage: %v", err)
	}

	// new the dependencies
	fileRepo := repository.NewFileRepository(db)
	driveHandler := handler.NewFileHandler(driveStore, fileRepo, "private")
	galleryHandler := handler.NewFileHandler(galleryStore, fileRepo, "public")
	authHandler := handler.NewAuthHandler(&cfg)

	// init the router and register
	mux := http.NewServeMux()
	router.Register(mux, driveHandler, galleryHandler, authHandler, cfg.JWTSecret)

	// init the web service
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: middleware.CORS(mux),
	}

	// start in goroutine
	go func() {
		fmt.Printf("Server listening on http://localhost:%s\n", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("\nShutting down cleanly...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)
}
