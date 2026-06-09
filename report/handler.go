package report

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/rafael-takahashi/slate/backend/slate"
)

type Store interface {
	Insert(ctx context.Context, r Report) error
}

type Handler struct {
	Store Store
	// RealIPHeader, when non-empty, names a reverse-proxy header trusted to
	// carry the client address. See clientIP.
	RealIPHeader string
}

type request struct {
	Path     string `json:"path"`
	Category string `json:"category"`
	Context  string `json:"context"`
}

func (h *Handler) Post(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, h.RealIPHeader)

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
		return
	}
	var req request
	if err := json.Unmarshal(raw, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	path, err := slate.ParsePath(req.Path)
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	category, err := ParseCategory(req.Category)
	if err != nil {
		http.Error(w, "invalid category", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(req.Context) > MaxContextChars {
		http.Error(w, "context too long", http.StatusBadRequest)
		return
	}

	if err := h.Store.Insert(r.Context(), Report{
		Path:       path,
		Category:   category,
		Context:    req.Context,
		ReporterIP: ip,
	}); err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
