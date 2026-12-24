package router

import (
	"cloud-drive/internal/handler"
	"cloud-drive/internal/middleware"
	"net/http"
)

func registerLocalFileRoutes(mux *http.ServeMux, filePrefix, folderPrefix string, h *handler.FileHandler, readWrap, writeWrap func(http.Handler) http.Handler) {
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
	handle("PATCH "+filePrefix, h.Rename, writeWrap)
	handle("DELETE "+filePrefix, h.Delete, writeWrap)
	if folderPrefix != "" {
		handle("POST "+folderPrefix, h.CreateFolder, writeWrap)
	}
}

func Register(
	mux *http.ServeMux,
	driveHandler, galleryHandler, musicHandler *handler.FileHandler,
	galleryUploadHandler *handler.GalleryUploadHandler,
	playlistHandler *handler.PlaylistHandler,
	authHandler *handler.AuthHandler,
	jwtSecret string,
	pipelineAPIKey string,
) {
	jwtAuth := middleware.JWT(jwtSecret)
	apiKeyAuth := middleware.APIKey(pipelineAPIKey)
	jwtOrAPIKey := middleware.JWTOrAPIKey(jwtSecret, pipelineAPIKey)

	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.Handle("GET /api/me", jwtAuth(http.HandlerFunc(authHandler.Me)))
	mux.Handle("GET /asset/", http.StripPrefix("/asset/", http.FileServer(http.Dir("asset"))))

	// Local-storage drives (Personal Drive & Music Drive)
	registerLocalFileRoutes(mux, "/api/drive/files", "/api/drive/folders", driveHandler, jwtAuth, jwtAuth)
	registerLocalFileRoutes(mux, "/api/music/files", "", musicHandler, jwtAuth, jwtAuth)
	mux.Handle("POST /api/music/files/batch-delete", jwtAuth(http.HandlerFunc(musicHandler.BatchDelete)))

	// Cloudflare R2 Gallery (presigned direct upload + metadata endpoints, zero VPS image I/O)
	mux.Handle("POST /api/upload/get-signature", jwtAuth(http.HandlerFunc(galleryUploadHandler.GetSignature)))
	mux.Handle("POST /api/upload/complete", jwtAuth(http.HandlerFunc(galleryUploadHandler.Complete)))
	mux.Handle("GET /api/gallery/thumbnails/missing", jwtOrAPIKey(http.HandlerFunc(galleryUploadHandler.ListMissingThumbnails)))
	mux.Handle("POST /api/gallery/thumbnails/mark", jwtOrAPIKey(http.HandlerFunc(galleryUploadHandler.MarkThumbnails)))
	mux.Handle("POST /api/gallery/pipeline/import", apiKeyAuth(http.HandlerFunc(galleryUploadHandler.PipelineImport)))
	mux.Handle("GET /api/gallery/reviews", jwtAuth(http.HandlerFunc(galleryUploadHandler.ListPendingReviews)))
	mux.Handle("POST /api/gallery/reviews/presign-replace", jwtAuth(http.HandlerFunc(galleryUploadHandler.PresignReviewReplace)))
	mux.Handle("POST /api/gallery/reviews/crop", jwtAuth(http.HandlerFunc(galleryUploadHandler.UpdateReviewCrop)))
	mux.Handle("POST /api/gallery/reviews/approve", jwtAuth(http.HandlerFunc(galleryUploadHandler.ApproveReview)))
	mux.Handle("POST /api/gallery/reviews/reject", jwtAuth(http.HandlerFunc(galleryUploadHandler.RejectReview)))
	mux.HandleFunc("GET /api/gallery/files", galleryHandler.List)
	mux.Handle("PATCH /api/gallery/files", jwtAuth(http.HandlerFunc(galleryHandler.Rename)))
	mux.Handle("DELETE /api/gallery/files", jwtAuth(http.HandlerFunc(galleryHandler.Delete)))
	mux.Handle("POST /api/gallery/folders", jwtAuth(http.HandlerFunc(galleryHandler.CreateFolder)))

	// Music playlists
	mux.Handle("GET /api/music/playlists", jwtAuth(http.HandlerFunc(playlistHandler.List)))
	mux.Handle("POST /api/music/playlists", jwtAuth(http.HandlerFunc(playlistHandler.Create)))
	mux.Handle("PATCH /api/music/playlists", jwtAuth(http.HandlerFunc(playlistHandler.Rename)))
	mux.Handle("DELETE /api/music/playlists", jwtAuth(http.HandlerFunc(playlistHandler.Delete)))
	mux.Handle("GET /api/music/playlists/tracks", jwtAuth(http.HandlerFunc(playlistHandler.ListTracks)))
	mux.Handle("POST /api/music/playlists/tracks", jwtAuth(http.HandlerFunc(playlistHandler.AddTracks)))
	mux.Handle("POST /api/music/playlists/tracks/remove", jwtAuth(http.HandlerFunc(playlistHandler.RemoveTracks)))
}
