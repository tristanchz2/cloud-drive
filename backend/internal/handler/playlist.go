package handler

import (
	"cloud-drive/internal/repository"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type PlaylistHandler struct {
	Repo *repository.PlaylistRepository
}

func NewPlaylistHandler(repo *repository.PlaylistRepository) *PlaylistHandler {
	return &PlaylistHandler{Repo: repo}
}

func (h *PlaylistHandler) List(w http.ResponseWriter, r *http.Request) {
	playlists, err := h.Repo.List(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, playlists, "success")
}

func (h *PlaylistHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		Error(w, http.StatusBadRequest, "invalid playlist name")
		return
	}

	id, err := newID()
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to generate playlist id")
		return
	}

	playlist, err := h.Repo.Create(r.Context(), id, strings.TrimSpace(req.Name))
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, playlist, "playlist created")
}

func (h *PlaylistHandler) Rename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || strings.TrimSpace(req.Name) == "" {
		Error(w, http.StatusBadRequest, "invalid request")
		return
	}

	newName := strings.TrimSpace(req.Name)
	if err := h.Repo.Rename(r.Context(), req.ID, newName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "playlist not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]string{"id": req.ID, "name": newName}, "renamed")
}

func (h *PlaylistHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	if err := h.Repo.Delete(r.Context(), id); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, nil, "deleted")
}

func (h *PlaylistHandler) ListTracks(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		Error(w, http.StatusBadRequest, "missing id")
		return
	}

	tracks, err := h.Repo.ListTracks(r.Context(), id)
	if err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, map[string]any{"files": tracks}, "success")
}

func (h *PlaylistHandler) AddTracks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PlaylistID string   `json:"playlist_id"`
		FileIDs    []string `json:"file_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PlaylistID == "" || len(req.FileIDs) == 0 {
		Error(w, http.StatusBadRequest, "invalid request")
		return
	}

	if err := h.Repo.AddTracks(r.Context(), req.PlaylistID, req.FileIDs); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			Error(w, http.StatusNotFound, "playlist not found")
			return
		}
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, nil, "added to playlist")
}

func (h *PlaylistHandler) RemoveTracks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PlaylistID string   `json:"playlist_id"`
		FileIDs    []string `json:"file_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PlaylistID == "" || len(req.FileIDs) == 0 {
		Error(w, http.StatusBadRequest, "invalid request")
		return
	}

	if err := h.Repo.RemoveTracks(r.Context(), req.PlaylistID, req.FileIDs); err != nil {
		Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	JSON(w, http.StatusOK, nil, "removed from playlist")
}
