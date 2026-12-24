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
	"strings"
	"syscall"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

func migrateFilesCheckConstraint(db *sql.DB) error {
	var tableSQL string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'files'`).Scan(&tableSQL)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if strings.Contains(tableSQL, "'music'") {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`
		CREATE TABLE files_new (
			id            TEXT PRIMARY KEY,
			drive_type    TEXT NOT NULL CHECK(drive_type IN ('private', 'public', 'music')),
			parent_id     TEXT NULL,
			name          TEXT NOT NULL,
			type          TEXT NOT NULL CHECK(type IN ('file', 'folder')),
			size          INTEGER DEFAULT 0,
			storage_path  TEXT NOT NULL,
			is_deleted    INTEGER DEFAULT 0,
			created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO files_new SELECT * FROM files;
		DROP TABLE files;
		ALTER TABLE files_new RENAME TO files;
		CREATE INDEX IF NOT EXISTS idx_files_list ON files(drive_type, parent_id, is_deleted);
	`); err != nil {
		return err
	}

	return tx.Commit()
}

func main() {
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

	if cfg.MusicStorage.IsTempDir {
		defer os.RemoveAll(cfg.MusicStorage.Dir)
		fmt.Printf("Using ephemeral music temp storage: %s (auto-deleted on exit)\n", cfg.MusicStorage.Dir)
	} else {
		fmt.Printf("Using persistent music storage: %s\n", cfg.MusicStorage.Dir)
	}

	var r2Store *storage.R2Storage
	if cfg.R2.IsConfigured() {
		r2Store, err = storage.NewR2Storage(context.Background(), cfg.R2)
		if err != nil {
			log.Fatalf("Failed to initialize Cloudflare R2 client: %v", err)
		}
		fmt.Printf("Using Cloudflare R2 gallery bucket: %s (public base: %s)\n", cfg.R2.BucketName, cfg.R2.PublicBaseURL)
	} else {
		fmt.Println("Warning: Cloudflare R2 env variables are not filled yet; gallery uploads will be disabled until configured")
	}

	// init SQLite database and apply schema
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	db.SetMaxOpenConns(1)
	defer db.Close()

	if err := migrateFilesCheckConstraint(db); err != nil {
		log.Fatalf("Failed to migrate schema: %v", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// new local storages (Personal Drive & Music Drive only)
	driveStore, err := storage.NewLocalStorage(cfg.DriveStorage.Dir)
	if err != nil {
		log.Fatalf("Failed to initialize drive storage: %v", err)
	}

	musicStore, err := storage.NewLocalStorage(cfg.MusicStorage.Dir)
	if err != nil {
		log.Fatalf("Failed to initialize music storage: %v", err)
	}

	// new dependencies
	fileRepo := repository.NewFileRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	playlistRepo := repository.NewPlaylistRepository(db)
	driveHandler := handler.NewFileHandler(driveStore, fileRepo, "private")
	galleryHandler := handler.NewGalleryFileHandler(r2Store, cfg.R2.PublicBaseURL, fileRepo)
	galleryUploadHandler := handler.NewGalleryUploadHandler(r2Store, cfg.R2.PublicBaseURL, fileRepo, reviewRepo)
	musicHandler := handler.NewFileHandler(musicStore, fileRepo, "music")
	playlistHandler := handler.NewPlaylistHandler(playlistRepo)
	authHandler := handler.NewAuthHandler(&cfg)

	// init router and register routes
	mux := http.NewServeMux()
	router.Register(mux, driveHandler, galleryHandler, musicHandler, galleryUploadHandler, playlistHandler, authHandler, cfg.JWTSecret, cfg.PipelineAPIKey)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: middleware.CORS(mux),
	}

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
