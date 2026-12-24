package handler

import (
	"cloud-drive/internal/repository"
	"cloud-drive/internal/storage"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

type FileHandler struct {
	Store         storage.Storage
	R2            *storage.R2Storage
	PublicBaseURL string
	Repo          *repository.FileRepository
	DriveType     string
}

func NewFileHandler(store storage.Storage, repo *repository.FileRepository, driveType string) *FileHandler {
	return &FileHandler{
		Store:     store,
		Repo:      repo,
		DriveType: driveType,
	}
}

func NewGalleryFileHandler(r2 *storage.R2Storage, publicBaseURL string, repo *repository.FileRepository) *FileHandler {
	return &FileHandler{
		R2:            r2,
		PublicBaseURL: publicBaseURL,
		Repo:          repo,
		DriveType:     "public",
	}
}

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func JSON(w http.ResponseWriter, code int, data any, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{
		Code:    code,
		Message: message,
	})
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

var allowedAudioExts = map[string]string{
	".mp3":  "audio/mpeg",
	".flac": "audio/flac",
	".wav":  "audio/wav",
	".aac":  "audio/aac",
	".ogg":  "audio/ogg",
	".m4a":  "audio/mp4",
	".opus": "audio/opus",
	".webm": "audio/webm",
}

var commonImageMimes = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".svg":  "image/svg+xml",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
}

func (h *FileHandler) resolveUniqueName(ctx context.Context, parentID *string, rawName string, isFolder bool) (string, error) {
	name := filepath.Base(rawName)
	exists, err := h.Repo.ExistsByName(ctx, h.DriveType, parentID, name)
	if err != nil {
		return "", err
	}
	if !exists {
		return name, nil
	}

	ext := ""
	stem := name
	if !isFolder {
		ext = filepath.Ext(name)
		stem = strings.TrimSuffix(name, ext)
	}

	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		exists, err := h.Repo.ExistsByName(ctx, h.DriveType, parentID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
}

// === Endpoints ===

// List returns files/folders in a parent folder (root when parent_id is omitted), or all files when all=1.
func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("all") == "1" {
		files, err := h.Repo.ListAllFiles(r.Context(), h.DriveType)
		if err != nil {
			Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		payload := map[string]any{
			"files":  files,
			"total":  len(files),
			"limit":  len(files),
			"offset": 0,
		}
		if h.PublicBaseURL != "" {
			payload["public_base_url"] = h.PublicBaseURL
		}
		JSON(w, http.StatusOK, payload, "success")
		return
	}

	var parentID *string
	if raw := r.URL.Query().Get("parent_id"); raw != "" {
		parentID = &raw
	}

	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}

	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 {
			offset = v
		}
	}

	files, err := h.Repo.ListByParent(r.Context(), h.DriveType, parentID, limit, offset)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	total, err := h.Repo.CountByParent(r.Context(), h.DriveType, parentID)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	payload := map[string]any{
		"files":  files,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}
	if h.PublicBaseURL != "" {
		payload["public_base_url"] = h.PublicBaseURL
	}
	JSON(w, http.StatusOK, payload, "success")
}

// Upload saves file content by SHA-256 hash on disk and records metadata in the DB.
func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if h.DriveType == "public" || h.Store == nil {
		Error(w, http.StatusGone, "gallery uploads are migrated to R2; use /api/upload/get-signature and /api/upload/complete")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	defer func() {
		if r.MultipartForm != nil {
			r.MultipartForm.RemoveAll()
		}
	}()

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		Error(w, http.StatusBadRequest, "file too large or invalid form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		Error(w, http.StatusBadRequest, err.Error())
		return
	}
	defer file.Close()

	if h.DriveType == "music" {
		if r.FormValue("parent_id") != "" {
			Error(w, http.StatusBadRequest, "music drive does not support folders")
			return
		}
		ext := strings.ToLower(filepath.Ext(header.Filename))
		if allowedAudioExts[ext] == "" {
			Error(w, http.StatusBadRequest, "only audio files are allowed in music drive")
			return
		}
	}

	var parentID *string
	if raw := r.FormValue("parent_id"); raw != "" {
		parent, err := h.Repo.GetByID(r.Context(), raw)
		if err != nil || parent.DriveType != h.DriveType || parent.Type != "folder" {
			Error(w, http.StatusBadRequest, "invalid parent folder")
			return
		}
		parentID = &raw
	}

	id, err := newID()
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate file id")
		return
	}

	name, err := h.resolveUniqueName(r.Context(), parentID, header.Filename, false)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	storageKey, size, err := h.Store.Save(file)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	record := &repository.File{
		ID:          id,
		DriveType:   h.DriveType,
		ParentID:    parentID,
		Name:        name,
		Type:        "file",
		Size:        size,
		StoragePath: storageKey,
	}

	if err := h.Repo.Create(r.Context(), record); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, record, "uploaded")
}

// CreateFolder creates a folder record in the DB (no folder is created on disk).
func (h *FileHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		Error(w, http.StatusBadRequest, "invalid folder name")
		return
	}

	if req.ParentID != nil && *req.ParentID != "" {
		parent, err := h.Repo.GetByID(r.Context(), *req.ParentID)
		if err != nil || parent.DriveType != h.DriveType || parent.Type != "folder" {
			Error(w, http.StatusBadRequest, "invalid parent folder")
			return
		}
	} else {
		req.ParentID = nil
	}

	id, err := newID()
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate folder id")
		return
	}

	name, err := h.resolveUniqueName(r.Context(), req.ParentID, req.Name, true)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	record := &repository.File{
		ID:          id,
		DriveType:   h.DriveType,
		ParentID:    req.ParentID,
		Name:        name,
		Type:        "folder",
		Size:        0,
		StoragePath: "",
	}

	if err := h.Repo.Create(r.Context(), record); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, record, "folder created")
}

// Download streams a file by its DB id.
func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	if h.DriveType == "public" || h.Store == nil {
		Error(w, http.StatusGone, "gallery files are served directly from Cloudflare R2")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	record, err := h.Repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "file not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if record.DriveType != h.DriveType || record.Type != "file" {
		Error(w, http.StatusNotFound, "file not found")
		return
	}

	rc, err := h.Store.Open(record.StoragePath)
	if err != nil {
		Error(w, http.StatusNotFound, err.Error())
		return
	}
	defer rc.Close()

	ext := strings.ToLower(filepath.Ext(record.Name))
	contentType := allowedAudioExts[ext]
	if contentType == "" {
		contentType = commonImageMimes[ext]
	}
	if contentType == "" {
		contentType = mime.TypeByExtension(ext)
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	disposition := "attachment"
	if r.URL.Query().Get("inline") == "1" {
		disposition = "inline"
		if h.DriveType == "public" {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
	}
	if disp := mime.FormatMediaType(disposition, map[string]string{"filename": filepath.Base(record.Name)}); disp != "" {
		w.Header().Set("Content-Disposition", disp)
	}

	if rs, ok := rc.(io.ReadSeeker); ok {
		http.ServeContent(w, r, record.Name, record.UpdatedAt, rs)
		return
	}
	io.Copy(w, rc)
}

// Delete soft-deletes a file or folder in the DB by id.
func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	record, err := h.Repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "file not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if record.DriveType != h.DriveType {
		Error(w, http.StatusNotFound, "file not found")
		return
	}

	if err := h.Repo.SoftDelete(r.Context(), id); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if h.R2 != nil && record.Type == "file" && strings.HasPrefix(record.StoragePath, "images/") {
		_ = h.R2.DeleteObject(r.Context(), record.StoragePath)
		if record.Thumbnail {
			if thumbKey := repository.DeriveThumbnailPath(record.StoragePath); thumbKey != "" {
				_ = h.R2.DeleteObject(r.Context(), thumbKey)
			}
		}
	}

	JSON(w, http.StatusOK, nil, "deleted")
}

// BatchDelete soft-deletes multiple files/folders by id in the same drive.
func (h *FileHandler) BatchDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
		Error(w, http.StatusBadRequest, "missing ids")
		return
	}

	deleted, err := h.Repo.SoftDeleteBatch(r.Context(), h.DriveType, req.IDs)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, map[string]int64{"deleted": deleted}, "deleted")
}

// Rename updates a file or folder's name in the DB, resolving duplicates with (1), (2), ...
func (h *FileHandler) Rename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		Error(w, http.StatusBadRequest, "invalid request")
		return
	}

	cleanName := filepath.Base(strings.TrimSpace(req.Name))
	if cleanName == "." || cleanName == "/" || cleanName == "" {
		Error(w, http.StatusBadRequest, "invalid name")
		return
	}

	record, err := h.Repo.GetByID(r.Context(), req.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "file not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if record.DriveType != h.DriveType {
		Error(w, http.StatusNotFound, "file not found")
		return
	}

	if record.Name == cleanName {
		JSON(w, http.StatusOK, record, "renamed")
		return
	}

	uniqueName, err := h.resolveUniqueName(r.Context(), record.ParentID, cleanName, record.Type == "folder")
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := h.Repo.Rename(r.Context(), req.ID, uniqueName); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	record.Name = uniqueName
	JSON(w, http.StatusOK, record, "renamed")
}
