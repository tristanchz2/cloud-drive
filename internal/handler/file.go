package handler

import (
	"net/http"
	"encoding/json"
	"io"
	"cloud-drive/internal/storage"
)

type FileHandler struct {
	Store storage.Storage
}

func NewFileHandler(store storage.Storage) *FileHandler {
	return &FileHandler{Store: store}
}

type Response struct {
    Code    int `json:"code"`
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

// === Endpoint ===

// GET file
func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	files, err := h.Store.List()
	if err != nil {
		Error(w, 500, err.Error())
		return
	}

	JSON(w, 200, files, "success")
}

// Upload
func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(nil, r.Body, 100<<20)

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

	err = h.Store.Save(header.Filename, file)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, nil, "uploaded")
}

// Download
func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("name")
	if filename == "" {
		Error(w, http.StatusBadRequest, "missing filename")
		return
	}

	rc, err := h.Store.Open(filename)
	if err != nil {
		Error(w, http.StatusNotFound, err.Error())
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	io.Copy(w, rc)
}

// Delete
func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("name")
	if filename == "" {
		Error(w, http.StatusBadRequest, "missing filename")
		return
	}

	err := h.Store.Delete(filename)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	JSON(w, http.StatusOK, nil, "deleted")
}