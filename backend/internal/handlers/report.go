package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/rafael-takahashi/slate/backend/internal/middleware"
	"github.com/rafael-takahashi/slate/backend/internal/ratelimit"
	"github.com/rafael-takahashi/slate/backend/internal/storage"
	"github.com/rafael-takahashi/slate/backend/internal/validate"
)

const maxReportContextChars = 500

var validCategories = map[string]struct{}{
	"spam":       {},
	"illegal":    {},
	"harassment": {},
	"csam":       {},
	"malware":    {},
	"other":      {},
}

type ReportHandler struct {
	Reports *storage.ReportRepo
	RL      *ratelimit.Limiter
}

type reportRequest struct {
	Path     string `json:"path"`
	Category string `json:"category"`
	Context  string `json:"context"`
}

func (h *ReportHandler) Post(w http.ResponseWriter, r *http.Request) {
	ip := middleware.ClientIP(r)
	if !h.RL.Allow(ip) {
		w.Header().Set("Retry-After", "12")
		writeError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "payload too large")
		return
	}
	var req reportRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	path, err := validate.NormalizePath(req.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}
	if _, ok := validCategories[req.Category]; !ok {
		writeError(w, http.StatusBadRequest, "invalid category")
		return
	}
	if len(req.Context) > maxReportContextChars {
		writeError(w, http.StatusBadRequest, "context too long")
		return
	}

	err = h.Reports.Insert(r.Context(), storage.Report{
		Path:       path,
		Category:   req.Category,
		Context:    req.Context,
		ReporterIP: ip,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "storage error")
		return
	}
	w.WriteHeader(http.StatusOK)
}
