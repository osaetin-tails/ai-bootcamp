package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/markdown-kb/backend/internal/application/ports"
	"github.com/markdown-kb/backend/internal/domain"
)

type ConfigHandler struct {
	configRepo ports.ConfigRepository
}

func NewConfigHandler(repo ports.ConfigRepository) *ConfigHandler {
	return &ConfigHandler{configRepo: repo}
}

func (h *ConfigHandler) Get(w http.ResponseWriter, r *http.Request) {
	config, err := h.configRepo.GetConfig(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

func (h *ConfigHandler) Update(w http.ResponseWriter, r *http.Request) {
	var config domain.Config
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.configRepo.SaveConfig(r.Context(), &config); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}
