package handler

import (
	"cloud-drive/internal/repository"
	"cloud-drive/internal/storage"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

var allowedGalleryImageExts = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".svg":  "image/svg+xml",
	".bmp":  "image/bmp",
}

var mimeToImageExt = map[string]string{
	"image/jpeg":    ".jpg",
	"image/png":     ".png",
	"image/gif":     ".gif",
	"image/webp":    ".webp",
	"image/avif":    ".avif",
	"image/svg+xml": ".svg",
	"image/bmp":     ".bmp",
}

type GalleryUploadHandler struct {
	R2            *storage.R2Storage
	PublicBaseURL string
	Repo          *repository.FileRepository
	ReviewRepo    *repository.ReviewRepository
}

func NewGalleryUploadHandler(
	r2 *storage.R2Storage,
	publicBaseURL string,
	repo *repository.FileRepository,
	reviewRepo *repository.ReviewRepository,
) *GalleryUploadHandler {
	return &GalleryUploadHandler{
		R2:            r2,
		PublicBaseURL: publicBaseURL,
		Repo:          repo,
		ReviewRepo:    reviewRepo,
	}
}

// GetSignature returns a short-lived Cloudflare R2 presigned PUT URL and target object path.
func (h *GalleryUploadHandler) GetSignature(w http.ResponseWriter, r *http.Request) {
	if h.R2 == nil {
		Error(w, http.StatusInternalServerError, "R2 storage is not configured in .env")
		return
	}

	var req struct {
		Filename         string `json:"filename"`
		FileType         string `json:"file_type"`
		IncludeThumbnail bool   `json:"include_thumbnail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(req.Filename)))
	contentType := strings.ToLower(strings.TrimSpace(req.FileType))
	if ext == "" && contentType != "" {
		ext = mimeToImageExt[contentType]
	}

	expectedMime, ok := allowedGalleryImageExts[ext]
	if !ok {
		Error(w, http.StatusBadRequest, "unsupported image format")
		return
	}
	if contentType == "" {
		contentType = expectedMime
	}

	filePath := fmt.Sprintf("images/%s%s", uuid.NewString(), ext)
	uploadURL, err := h.R2.PresignPut(r.Context(), filePath, contentType, 10*time.Minute)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to sign R2 upload url: "+err.Error())
		return
	}

	res := map[string]any{
		"code":       http.StatusOK,
		"upload_url": uploadURL,
		"file_path":  filePath,
	}

	if req.IncludeThumbnail {
		thumbPath := repository.DeriveThumbnailPath(filePath)
		thumbUploadURL, err := h.R2.PresignPutWithCacheControl(
			r.Context(),
			thumbPath,
			"image/webp",
			"public, max-age=31536000, immutable",
			10*time.Minute,
		)
		if err != nil {
			Error(w, http.StatusInternalServerError, "failed to sign R2 thumbnail upload url: "+err.Error())
			return
		}
		res["thumbnail_path"] = thumbPath
		res["thumbnail_upload_url"] = thumbUploadURL
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func (h *GalleryUploadHandler) resolveGalleryName(ctx context.Context, parentID *string, rawName string) (string, error) {
	name := filepath.Base(rawName)
	exists, err := h.Repo.ExistsByName(ctx, "public", parentID, name)
	if err != nil {
		return "", err
	}
	if !exists {
		return name, nil
	}

	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		exists, err := h.Repo.ExistsByName(ctx, "public", parentID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
}

// Complete records a direct-to-R2 uploaded image's base path and metadata in SQLite.
func (h *GalleryUploadHandler) Complete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath  string  `json:"file_path"`
		Title     string  `json:"title"`
		Size      int64   `json:"size"`
		ParentID  *string `json:"parent_id"`
		Thumbnail bool    `json:"thumbnail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cleanKey := strings.TrimPrefix(strings.TrimSpace(req.FilePath), "/")
	if !strings.HasPrefix(cleanKey, "images/") || strings.Contains(cleanKey, "..") || strings.Contains(cleanKey, "\\") {
		Error(w, http.StatusBadRequest, "invalid file_path")
		return
	}
	ext := strings.ToLower(filepath.Ext(cleanKey))
	if _, ok := allowedGalleryImageExts[ext]; !ok {
		Error(w, http.StatusBadRequest, "invalid image extension in file_path")
		return
	}

	var parentID *string
	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		pid := strings.TrimSpace(*req.ParentID)
		parent, err := h.Repo.GetByID(r.Context(), pid)
		if err != nil || parent.DriveType != "public" || parent.Type != "folder" {
			Error(w, http.StatusBadRequest, "invalid parent folder")
			return
		}
		parentID = &pid
	}

	rawTitle := strings.TrimSpace(req.Title)
	if rawTitle == "" {
		rawTitle = filepath.Base(cleanKey)
	} else if filepath.Ext(rawTitle) == "" {
		rawTitle += ext
	}

	uniqueName, err := h.resolveGalleryName(r.Context(), parentID, rawTitle)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := newID()
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate id")
		return
	}

	record := &repository.File{
		ID:          id,
		DriveType:   "public",
		ParentID:    parentID,
		Name:        uniqueName,
		Type:        "file",
		Size:        req.Size,
		FilePath:    cleanKey,
		Thumbnail:   req.Thumbnail,
		StoragePath: cleanKey,
	}

	if err := h.Repo.Create(r.Context(), record); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, record, "completed")
}

// ListMissingThumbnails returns gallery images that do not yet have a pre-generated R2 thumbnail.
func (h *GalleryUploadHandler) ListMissingThumbnails(w http.ResponseWriter, r *http.Request) {
	files, err := h.Repo.ListGalleryMissingThumbnails(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	type missingItem struct {
		ID            string    `json:"id"`
		Name          string    `json:"name"`
		FilePath      string    `json:"file_path"`
		ThumbnailPath string    `json:"thumbnail_path"`
		Size          int64     `json:"size"`
		CreatedAt     time.Time `json:"created_at"`
	}

	items := make([]missingItem, 0, len(files))
	for _, f := range files {
		items = append(items, missingItem{
			ID:            f.ID,
			Name:          f.Name,
			FilePath:      f.FilePath,
			ThumbnailPath: repository.DeriveThumbnailPath(f.StoragePath),
			Size:          f.Size,
			CreatedAt:     f.CreatedAt,
		})
	}

	payload := map[string]any{
		"files": items,
		"total": len(items),
	}
	if h.PublicBaseURL != "" {
		payload["public_base_url"] = h.PublicBaseURL
	}
	JSON(w, http.StatusOK, payload, "success")
}

// MarkThumbnails marks a list of gallery images (by id and/or file_path) as having a thumbnail in R2.
func (h *GalleryUploadHandler) MarkThumbnails(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs       []string `json:"ids"`
		FilePaths []string `json:"file_paths"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(req.IDs) == 0 && len(req.FilePaths) == 0 {
		Error(w, http.StatusBadRequest, "missing ids or file_paths")
		return
	}

	updated, err := h.Repo.MarkGalleryThumbnails(r.Context(), req.IDs, req.FilePaths)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, map[string]int64{"updated": updated}, "marked")
}

type pipelineImportItem struct {
	Name            string  `json:"name"`
	FilePath        string  `json:"file_path"`
	ThumbnailPath   string  `json:"thumbnail_path"`
	HasThumbnail    *bool   `json:"has_thumbnail"`
	Size            int64   `json:"size"`
	ParentID        *string `json:"parent_id"`
	ReviewRequired  *bool   `json:"review_required"`
	ReviewedRequired *bool  `json:"reviewed_required"`
	ReviwedRequired *bool   `json:"reviwed_required"`
}

func resolveReviewFlag(flags ...*bool) bool {
	for _, f := range flags {
		if f != nil {
			return *f
		}
	}
	return false
}

// PipelineImport registers gallery images (+ optional thumbnails) uploaded to R2 by an external pipeline.
func (h *GalleryUploadHandler) PipelineImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Items            []pipelineImportItem `json:"items"`
		Name             string               `json:"name"`
		FilePath         string               `json:"file_path"`
		ThumbnailPath    string               `json:"thumbnail_path"`
		HasThumbnail     *bool                `json:"has_thumbnail"`
		Size             int64                `json:"size"`
		ParentID         *string              `json:"parent_id"`
		ReviewRequired   *bool                `json:"review_required"`
		ReviewedRequired *bool                `json:"reviewed_required"`
		ReviwedRequired  *bool                `json:"reviwed_required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	items := req.Items
	if len(items) == 0 && strings.TrimSpace(req.FilePath) != "" {
		items = []pipelineImportItem{{
			Name:             req.Name,
			FilePath:         req.FilePath,
			ThumbnailPath:    req.ThumbnailPath,
			HasThumbnail:     req.HasThumbnail,
			Size:             req.Size,
			ParentID:         req.ParentID,
			ReviewRequired:   req.ReviewRequired,
			ReviewedRequired: req.ReviewedRequired,
			ReviwedRequired:  req.ReviwedRequired,
		}}
	}
	if len(items) == 0 {
		Error(w, http.StatusBadRequest, "items is required")
		return
	}

	defaultReview := resolveReviewFlag(req.ReviewRequired, req.ReviewedRequired, req.ReviwedRequired)
	created := make([]*repository.File, 0, len(items))
	queued := make([]*repository.GalleryReviewItem, 0, len(items))

	for _, item := range items {
		cleanKey := strings.TrimPrefix(strings.TrimSpace(item.FilePath), "/")
		if !strings.HasPrefix(cleanKey, "images/") || strings.Contains(cleanKey, "..") || strings.Contains(cleanKey, "\\") {
			Error(w, http.StatusBadRequest, "invalid file_path: "+item.FilePath)
			return
		}
		ext := strings.ToLower(filepath.Ext(cleanKey))
		if _, ok := allowedGalleryImageExts[ext]; !ok {
			Error(w, http.StatusBadRequest, "invalid image extension in file_path: "+item.FilePath)
			return
		}

		cleanThumb := strings.TrimPrefix(strings.TrimSpace(item.ThumbnailPath), "/")
		if cleanThumb != "" && (strings.Contains(cleanThumb, "..") || strings.Contains(cleanThumb, "\\")) {
			Error(w, http.StatusBadRequest, "invalid thumbnail_path: "+item.ThumbnailPath)
			return
		}

		hasThumb := cleanThumb != ""
		if item.HasThumbnail != nil {
			hasThumb = *item.HasThumbnail
		}

		var parentID *string
		if item.ParentID != nil && strings.TrimSpace(*item.ParentID) != "" {
			pid := strings.TrimSpace(*item.ParentID)
			parent, err := h.Repo.GetByID(r.Context(), pid)
			if err != nil || parent.DriveType != "public" || parent.Type != "folder" {
				Error(w, http.StatusBadRequest, "invalid parent_id: "+pid)
				return
			}
			parentID = &pid
		}

		rawName := strings.TrimSpace(item.Name)
		if rawName == "" {
			rawName = filepath.Base(cleanKey)
		} else if filepath.Ext(rawName) == "" {
			rawName += ext
		}

		id, err := newID()
		if err != nil {
			Error(w, http.StatusInternalServerError, "failed to generate id")
			return
		}

		needsReview := defaultReview
		if item.ReviewRequired != nil || item.ReviewedRequired != nil || item.ReviwedRequired != nil {
			needsReview = resolveReviewFlag(item.ReviewRequired, item.ReviewedRequired, item.ReviwedRequired)
		}

		if needsReview {
			if h.ReviewRepo == nil {
				Error(w, http.StatusInternalServerError, "review repository not initialized")
				return
			}
			if cleanThumb == "" && hasThumb {
				cleanThumb = repository.DeriveThumbnailPath(cleanKey)
			}
			reviewItem := &repository.GalleryReviewItem{
				ID:            id,
				ParentID:      parentID,
				Name:          rawName,
				Size:          item.Size,
				FilePath:      cleanKey,
				ThumbnailPath: cleanThumb,
				HasThumbnail:  hasThumb,
				Status:        "pending",
			}
			if err := h.ReviewRepo.Create(r.Context(), reviewItem); err != nil {
				Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			queued = append(queued, reviewItem)
			continue
		}

		uniqueName, err := h.resolveGalleryName(r.Context(), parentID, rawName)
		if err != nil {
			Error(w, http.StatusInternalServerError, err.Error())
			return
		}

		record := &repository.File{
			ID:          id,
			DriveType:   "public",
			ParentID:    parentID,
			Name:        uniqueName,
			Type:        "file",
			Size:        item.Size,
			FilePath:    cleanKey,
			Thumbnail:   hasThumb,
			StoragePath: cleanKey,
		}
		if err := h.Repo.Create(r.Context(), record); err != nil {
			Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		created = append(created, record)
	}

	JSON(w, http.StatusOK, map[string]any{
		"imported": len(created) + len(queued),
		"files":    created,
		"pending":  queued,
	}, "imported")
}

// ListPendingReviews returns all pending gallery items awaiting manual admin review.
func (h *GalleryUploadHandler) ListPendingReviews(w http.ResponseWriter, r *http.Request) {
	items, err := h.ReviewRepo.ListPending(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	payload := map[string]any{
		"items": items,
		"total": len(items),
	}
	if h.PublicBaseURL != "" {
		payload["public_base_url"] = h.PublicBaseURL
	}
	JSON(w, http.StatusOK, payload, "success")
}

// PresignReviewReplace issues presigned R2 PUT URLs so the admin can overwrite an image/thumbnail after client-side cropping.
func (h *GalleryUploadHandler) PresignReviewReplace(w http.ResponseWriter, r *http.Request) {
	if h.R2 == nil {
		Error(w, http.StatusInternalServerError, "R2 storage is not configured in .env")
		return
	}

	var req struct {
		ID               string `json:"id"`
		ContentType      string `json:"content_type"`
		IncludeThumbnail bool   `json:"include_thumbnail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	item, err := h.ReviewRepo.GetByID(r.Context(), strings.TrimSpace(req.ID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "review item not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.Status != "pending" {
		Error(w, http.StatusBadRequest, "review item is not pending")
		return
	}

	ext := strings.ToLower(filepath.Ext(item.FilePath))
	contentType := strings.TrimSpace(req.ContentType)
	if contentType == "" {
		contentType = allowedGalleryImageExts[ext]
	}

	// Use a fresh UUID key so Cloudflare CDN edge cache never serves stale pre-crop bytes
	newFilePath := fmt.Sprintf("images/%s%s", uuid.NewString(), ext)
	uploadURL, err := h.R2.PresignPut(r.Context(), newFilePath, contentType, 10*time.Minute)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to sign R2 upload url: "+err.Error())
		return
	}

	res := map[string]any{
		"upload_url": uploadURL,
		"file_path":  newFilePath,
	}

	if req.IncludeThumbnail {
		thumbKey := repository.DeriveThumbnailPath(newFilePath)
		thumbURL, err := h.R2.PresignPutWithCacheControl(
			r.Context(),
			thumbKey,
			"image/webp",
			"public, max-age=31536000, immutable",
			10*time.Minute,
		)
		if err != nil {
			Error(w, http.StatusInternalServerError, "failed to sign R2 thumbnail upload url: "+err.Error())
			return
		}
		res["thumbnail_path"] = thumbKey
		res["thumbnail_upload_url"] = thumbURL
	}

	JSON(w, http.StatusOK, res, "presigned")
}

// UpdateReviewCrop updates file_path/size/thumbnail metadata on a pending review item and deletes replaced R2 objects.
func (h *GalleryUploadHandler) UpdateReviewCrop(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID            string `json:"id"`
		FilePath      string `json:"file_path"`
		Size          int64  `json:"size"`
		ThumbnailPath string `json:"thumbnail_path"`
		HasThumbnail  bool   `json:"has_thumbnail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	id := strings.TrimSpace(req.ID)
	oldItem, err := h.ReviewRepo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "review item not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	newFilePath := strings.TrimPrefix(strings.TrimSpace(req.FilePath), "/")
	if newFilePath != "" && (!strings.HasPrefix(newFilePath, "images/") || strings.Contains(newFilePath, "..") || strings.Contains(newFilePath, "\\")) {
		Error(w, http.StatusBadRequest, "invalid file_path")
		return
	}
	newThumbPath := strings.TrimPrefix(strings.TrimSpace(req.ThumbnailPath), "/")
	if newThumbPath != "" && (strings.Contains(newThumbPath, "..") || strings.Contains(newThumbPath, "\\")) {
		Error(w, http.StatusBadRequest, "invalid thumbnail_path")
		return
	}

	if err := h.ReviewRepo.UpdateAfterCrop(r.Context(), id, newFilePath, req.Size, newThumbPath, req.HasThumbnail); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Clean up replaced R2 objects so no orphan data remains
	if h.R2 != nil && newFilePath != "" && newFilePath != oldItem.FilePath {
		if oldItem.FilePath != "" {
			_ = h.R2.DeleteObject(r.Context(), oldItem.FilePath)
		}
		oldThumb := oldItem.ThumbnailPath
		if oldThumb == "" && oldItem.HasThumbnail {
			oldThumb = repository.DeriveThumbnailPath(oldItem.FilePath)
		}
		if oldThumb != "" && oldThumb != newThumbPath {
			_ = h.R2.DeleteObject(r.Context(), oldThumb)
		}
	}

	JSON(w, http.StatusOK, nil, "updated")
}

// ApproveReview moves a pending review item into the public gallery files table.
func (h *GalleryUploadHandler) ApproveReview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Size         int64  `json:"size"`
		HasThumbnail *bool  `json:"has_thumbnail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	item, err := h.ReviewRepo.GetByID(r.Context(), strings.TrimSpace(req.ID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "review item not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.Status != "pending" {
		Error(w, http.StatusBadRequest, "review item already processed")
		return
	}

	rawName := strings.TrimSpace(req.Name)
	if rawName == "" {
		rawName = item.Name
	}
	uniqueName, err := h.resolveGalleryName(r.Context(), item.ParentID, rawName)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	fileID, err := newID()
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate id")
		return
	}

	size := item.Size
	if req.Size > 0 {
		size = req.Size
	}
	hasThumb := item.HasThumbnail
	if req.HasThumbnail != nil {
		hasThumb = *req.HasThumbnail
	}

	record := &repository.File{
		ID:          fileID,
		DriveType:   "public",
		ParentID:    item.ParentID,
		Name:        uniqueName,
		Type:        "file",
		Size:        size,
		FilePath:    item.FilePath,
		Thumbnail:   hasThumb,
		StoragePath: item.FilePath,
	}
	if err := h.Repo.Create(r.Context(), record); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.ReviewRepo.UpdateStatus(r.Context(), item.ID, "approved"); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, record, "approved")
}

// RejectReview marks a pending review item rejected and removes its objects from R2.
func (h *GalleryUploadHandler) RejectReview(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		var req struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		id = strings.TrimSpace(req.ID)
	}
	if id == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	item, err := h.ReviewRepo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "review item not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item.Status != "pending" {
		Error(w, http.StatusBadRequest, "review item already processed")
		return
	}

	if h.R2 != nil {
		if item.FilePath != "" {
			_ = h.R2.DeleteObject(r.Context(), item.FilePath)
		}
		thumbKey := item.ThumbnailPath
		if thumbKey == "" && item.HasThumbnail {
			thumbKey = repository.DeriveThumbnailPath(item.FilePath)
		}
		if thumbKey != "" {
			_ = h.R2.DeleteObject(r.Context(), thumbKey)
		}
	}

	if err := h.ReviewRepo.UpdateStatus(r.Context(), item.ID, "rejected"); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, nil, "rejected")
}
