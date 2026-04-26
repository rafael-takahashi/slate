package handlers

import (
	"net/http"

	"github.com/rafael-takahashi/slate/backend/internal/pow"
)

type PoWHandler struct {
	PoW *pow.Service
}

type challengeResponse struct {
	Challenge  string `json:"challenge"`
	Difficulty int    `json:"difficulty"`
}

func (h *PoWHandler) Challenge(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, challengeResponse{
		Challenge:  h.PoW.Challenge(),
		Difficulty: h.PoW.Difficulty(),
	})
}
