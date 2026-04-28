package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"

	"encoding/json"

	"github.com/go-chi/chi/v5"

	"github.com/rafael-takahashi/slate/backend/internal/storage"
	"github.com/rafael-takahashi/slate/backend/internal/validate"
)

const (
	maxContentBytes = 100 * 1024
	maxBodyBytes    = maxContentBytes + 4096
)

type SlateStore interface {
	GetOrCreate(ctx context.Context, path string) (storage.Slate, error)
	Write(ctx context.Context, path, content string, baseVersion int) (int, error)
}

type SlateHandler struct {
	Slates SlateStore
}

type slateResponse struct {
	Content string `json:"content"`
	Version int    `json:"version"`
}

type writeRequest struct {
	Content     string `json:"content"`
	BaseVersion int    `json:"base_version"`
}

type writeResponse struct {
	Version int `json:"version"`
}

func (h *SlateHandler) Get(w http.ResponseWriter, r *http.Request) {
	path, err := validate.NormalizePath(chi.URLParam(r, "*"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	s, err := h.Slates.GetOrCreate(r.Context(), path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "storage error")
		return
	}
	writeJSON(w, http.StatusOK, slateResponse{Content: s.Content, Version: s.Version})
}

func (h *SlateHandler) Post(w http.ResponseWriter, r *http.Request) {
	path, err := validate.NormalizePath(chi.URLParam(r, "*"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodyBytes))
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	var req writeRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	if len(req.Content) > maxContentBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "content exceeds 100KB")
		return
	}

	newVersion, err := h.Slates.Write(r.Context(), path, req.Content, req.BaseVersion)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, writeResponse{Version: newVersion})
	case errors.Is(err, storage.ErrLocked):
		writeError(w, http.StatusLocked, "page locked")
	case errors.Is(err, storage.ErrBadBase):
		writeError(w, http.StatusBadRequest, "base_version ahead of server")
	case errors.Is(err, storage.ErrConflict):
		current, gerr := h.Slates.GetOrCreate(r.Context(), path)
		if gerr != nil {
			writeError(w, http.StatusInternalServerError, "storage error")
			return
		}
		writeJSON(w, http.StatusConflict, slateResponse{Content: current.Content, Version: current.Version})
	default:
		writeError(w, http.StatusInternalServerError, "storage error")
	}
}
