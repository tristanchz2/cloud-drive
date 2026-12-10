package main

import (
	"cloud-drive/internal/config"
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"cloud-drive/internal/router"
	"cloud-drive/internal/storage"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// load the env file
	cfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.IsTempDir {
		defer os.RemoveAll(cfg.StorageDir)
		fmt.Printf("Using ephemeral temp storage: %s (auto-deleted on exit)\n", cfg.StorageDir)
	} else {
		fmt.Printf("Using persistent storage: %s\n", cfg.StorageDir)
	}

	// new the storage
	store, err := storage.NewLocalStorage(cfg.StorageDir)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// new the dependency
	fileHandler := handler.NewFileHandler(store)

	// init the router and register
	mux := http.NewServeMux()
	router.Register(mux, fileHandler)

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