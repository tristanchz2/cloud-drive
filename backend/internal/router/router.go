package router

import (
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"net/http"
)

func registerFileRoutes(mux *http.ServeMux, prefix string, h *handler.FileHandler, readWrap, writeWrap func(http.Handler) http.Handler) {
	handle := func(pattern string, fn http.HandlerFunc, wrap func(http.Handler) http.Handler) {
		var target http.Handler = fn
		if wrap != nil {
			target = wrap(target)
		}
		mux.Handle(pattern, target)
	}

	handle("GET "+prefix, h.List, readWrap)
	handle("GET "+prefix+"/download", h.Download, readWrap)
	handle("POST "+prefix, h.Upload, writeWrap)
	handle("DELETE "+prefix, h.Delete, writeWrap)
}

func Register(mux *http.ServeMux, driveHandler, galleryHandler *handler.FileHandler, authHandler *handler.AuthHandler, jwtSecret string) {
	jwtAuth := middleware.JWT(jwtSecret)

	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/me", jwtAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /asset/", http.StripPrefix("/asset/", http.FileServer(http.Dir("asset"))))

	registerFileRoutes(mux, "/api/drive/files", driveHandler, jwtAuth, jwtAuth)
	registerFileRoutes(mux, "/api/gallery/files", galleryHandler, nil, jwtAuth)
}
