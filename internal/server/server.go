package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"sync"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

// SettingsServer serves the embedded localhost UI and JSON config API.
type SettingsServer struct {
	mu         sync.RWMutex
	cfgPath    string
	cfg        config.Config
	onUpdate   func(config.Config)
}

func NewSettingsServer(cfgPath string, initial config.Config, onUpdate func(config.Config)) *SettingsServer {
	return &SettingsServer{cfgPath: cfgPath, cfg: initial, onUpdate: onUpdate}
}

func (s *SettingsServer) Handler() (http.Handler, error) {
	sub, err := fs.Sub(StaticAssets, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/config", s.handleConfig)
	return mux, nil
}

func (s *SettingsServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		defer s.mu.RUnlock()
		_ = json.NewEncoder(w).Encode(s.cfg)
	case http.MethodPut:
		var next config.Config
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
			return
		}
		if err := config.Save(s.cfgPath, next); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.mu.Lock()
		s.cfg = next
		s.mu.Unlock()
		if s.onUpdate != nil {
			s.onUpdate(next)
		}
		_ = json.NewEncoder(w).Encode(next)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}