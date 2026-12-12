package router

import (
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"net/http"
)

func registerFileRoutes(mux *http.ServeMux, filePrefix, folderPrefix string, h *handler.FileHandler, readWrap, writeWrap func(http.Handler) http.Handler) {
	handle := func(pattern string, fn http.HandlerFunc, wrap func(http.Handler) http.Handler) {
		var target http.Handler = fn
		if wrap != nil {
			target = wrap(target)
		}
		mux.Handle(pattern, target)
	}

	handle("GET "+filePrefix, h.List, readWrap)
	handle("GET "+filePrefix+"/download", h.Download, readWrap)
	handle("POST "+filePrefix, h.Upload, writeWrap)
	handle("DELETE "+filePrefix, h.Delete, writeWrap)
	if folderPrefix != "" {
		handle("POST "+folderPrefix, h.CreateFolder, writeWrap)
	}
}

func Register(mux *http.ServeMux, driveHandler, galleryHandler, musicHandler *handler.FileHandler, authHandler *handler.AuthHandler, jwtSecret string) {
	jwtAuth := middleware.JWT(jwtSecret)

	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/me", jwtAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /asset/", http.StripPrefix("/asset/", http.FileServer(http.Dir("asset"))))

	registerFileRoutes(mux, "/api/drive/files", "/api/drive/folders", driveHandler, jwtAuth, jwtAuth)
	registerFileRoutes(mux, "/api/gallery/files", "/api/gallery/folders", galleryHandler, nil, jwtAuth)
	registerFileRoutes(mux, "/api/music/files", "", musicHandler, jwtAuth, jwtAuth)
	mux.Handle("POST /api/music/files/batch-delete", jwtAuth(http.HandlerFunc(musicHandler.BatchDelete)))
}
