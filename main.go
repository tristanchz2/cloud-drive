package main

import (
	"cloud-drive/internal/config"
	"cloud-drive/internal/storage"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 1. Load configuration from .env (or OS environment)
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// If using a temporary directory for local dev, clean it up on Ctrl+C
	if cfg.IsTempDir {
		defer os.RemoveAll(cfg.StorageDir)
		fmt.Printf("Using ephemeral temp storage: %s (auto-deleted on exit)\n", cfg.StorageDir)
	} else {
		fmt.Printf("Using persistent storage: %s\n", cfg.StorageDir)
	}

	// 2. Initialize local storage
	store, err := storage.NewLocalStorage(cfg.StorageDir)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// 3. Register initial routes
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":      "ok",
			"storage_dir": cfg.StorageDir,
		})
	})

	// Quick test route using store.List()
	mux.HandleFunc("GET /api/files", func(w http.ResponseWriter, r *http.Request) {
		files, err := store.List()
		if err != nil {
			http.Error(w, "Failed to list files", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(files)
	})

	// 4. Listen for Ctrl+C (SIGINT/SIGTERM) so defer cleanup runs cleanly
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	go func() {
		fmt.Printf("Server listening on http://localhost:%s\n", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop // Block until Ctrl+C
	fmt.Println("\nShutting down cleanly...")
}