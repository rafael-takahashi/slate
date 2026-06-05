package slate

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxBodyBytes bounds the raw request body. JSON string escaping can expand a
// character up to 6 bytes (\uXXXX), so the body ceiling is sized well above
// MaxContentBytes to avoid rejecting legitimate max-size content before the
// decoded-length check runs.
const maxBodyBytes = 6*MaxContentBytes + 1024

// Store is the persistence the handler needs.
type Store interface {
	Get(ctx context.Context, path Path) (Slate, error)
	Write(ctx context.Context, path Path, content string, baseVersion int) (int, error)
}

// Handler serves the slate HTTP endpoints.
type Handler struct {
	Store Store
}

type response struct {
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

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	path, err := ParsePath(r.PathValue("path"))
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	s, err := h.Store.Get(r.Context(), path)
	if errors.Is(err, ErrNotFound) {
		// Reads never create rows; an unwritten path is an empty slate.
		s = Slate{}
	} else if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response{Content: s.Content, Version: s.Version})
}

func (h *Handler) Post(w http.ResponseWriter, r *http.Request) {
	path, err := ParsePath(r.PathValue("path"))
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodyBytes))
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
		return
	}
	var req writeRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if len(req.Content) > MaxContentBytes {
		http.Error(w, "content exceeds 100KB", http.StatusRequestEntityTooLarge)
		return
	}

	newVersion, err := h.Store.Write(r.Context(), path, req.Content, req.BaseVersion)
	switch {
	case err == nil:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(writeResponse{Version: newVersion})
	case errors.Is(err, ErrLocked):
		http.Error(w, "page locked", http.StatusLocked)
	case errors.Is(err, ErrBadBase):
		http.Error(w, "base_version ahead of server", http.StatusBadRequest)
	case errors.Is(err, ErrConflict):
		current, gerr := h.Store.Get(r.Context(), path)
		if gerr != nil {
			http.Error(w, "storage error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(response{Content: current.Content, Version: current.Version})
	default:
		http.Error(w, "storage error", http.StatusInternalServerError)
	}
}
