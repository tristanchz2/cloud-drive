package router

import (
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"net/http"
)

func registerFileRoutes(mux *http.ServeMux, prefix string, h *handler.FileHandler, wrap func(http.Handler) http.Handler) {
	handle := func(pattern string, fn http.HandlerFunc) {
		var target http.Handler = fn
		if wrap != nil {
			target = wrap(target)
		}
		mux.Handle(pattern, target)
	}

	handle("GET "+prefix, h.List)
	handle("POST "+prefix, h.Upload)
	handle("GET "+prefix+"/download", h.Download)
	handle("DELETE "+prefix, h.Delete)
}

func Register(mux *http.ServeMux, driveHandler, galleryHandler *handler.FileHandler, authHandler *handler.AuthHandler, jwtSecret string) {
	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	registerFileRoutes(mux, "/api/drive/files", driveHandler, middleware.JWT(jwtSecret))
	registerFileRoutes(mux, "/api/gallery/files", galleryHandler, nil)
}
