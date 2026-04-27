package handlers

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/rafael-takahashi/slate/backend/internal/storage"
	"github.com/rafael-takahashi/slate/backend/internal/validate"
)

type AdminHandler struct {
	Slates *storage.SlateRepo
	Token  string
}

func (h *AdminHandler) Takedown(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		writeError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}
	got := auth[len(prefix):]
	if subtle.ConstantTimeCompare([]byte(got), []byte(h.Token)) != 1 {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	path, err := validate.NormalizePath(chi.URLParam(r, "*"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	if err := h.Slates.Takedown(r.Context(), path); err != nil {
		writeError(w, http.StatusInternalServerError, "storage error")
		return
	}
	w.WriteHeader(http.StatusOK)
}
