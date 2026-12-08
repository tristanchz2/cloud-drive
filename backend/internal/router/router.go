package router

import (
	"net/http"
	"cloud-drive/internal/handler"
)

func Register(mux *http.ServeMux, fileHandler *handler.FileHandler) {
	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("GET /api/files", fileHandler.List)
	mux.HandleFunc("POST /api/files", fileHandler.Upload)
	mux.HandleFunc("GET /api/files/download", fileHandler.Download)
	mux.HandleFunc("DELETE /api/files", fileHandler.Delete)
}