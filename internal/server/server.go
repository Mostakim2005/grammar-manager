package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Mostakim2005/grammar-manager/internal/config"
	"github.com/Mostakim2005/grammar-manager/internal/llm"
	"github.com/Mostakim2005/grammar-manager/internal/win32"
)

// SettingsServer serves the embedded localhost UI and JSON config API.
type SettingsServer struct {
	mu     sync.Mutex
	store  *config.Store
	router *llm.Router
	srv    *http.Server
	url    string
}

// NewSettingsServer wires the localhost HTTP server to a live config.Store and llm.Router.
func NewSettingsServer(store *config.Store, router *llm.Router) *SettingsServer {
	if router == nil {
		router = &llm.Router{}
	}
	return &SettingsServer{
		store:  store,
		router: router,
	}
}

// Handler builds the HTTP mux serving static assets and /api/* endpoints.
func (s *SettingsServer) Handler() (http.Handler, error) {
	sub, err := fs.Sub(StaticAssets, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/test-provider", s.handleTestProvider)
	return requireLoopback(mux), nil
}

// requireLoopback rejects requests whose Host is not a loopback name and blocks
// cross-site writes, so a page in the user's browser cannot rewrite config.json.
func requireLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "host not allowed", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin := r.Header.Get("Origin"); origin != "" && !originMatchesHost(origin, r.Host) {
				http.Error(w, "cross-origin request rejected", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(host string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	switch strings.ToLower(strings.Trim(name, "[]")) {
	case "127.0.0.1", "localhost", "::1":
		return true
	default:
		return false
	}
}

func originMatchesHost(origin, host string) bool {
	trimmed := strings.TrimSuffix(strings.TrimPrefix(origin, "http://"), "/")
	trimmed = strings.TrimSuffix(strings.TrimPrefix(trimmed, "https://"), "/")
	return strings.EqualFold(trimmed, host)
}

// EnsureStarted lazily binds 127.0.0.1:<SettingsPort> (falling back to an ephemeral port) and starts serving.
func (s *SettingsServer) EnsureStarted() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.srv != nil && s.url != "" {
		return s.url, nil
	}

	handler, err := s.Handler()
	if err != nil {
		return "", err
	}

	port := s.store.Get().SettingsPort
	if port <= 0 {
		port = 38471
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", fmt.Errorf("bind localhost settings server: %w", err)
		}
	}

	s.srv = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	s.url = fmt.Sprintf("http://%s", ln.Addr().String())
	go func() {
		_ = s.srv.Serve(ln)
	}()
	return s.url, nil
}

// Close gracefully shuts down the localhost HTTP server if started.
func (s *SettingsServer) Close() error {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.url = ""
	s.mu.Unlock()

	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func (s *SettingsServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *SettingsServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(s.store.Get())
	case http.MethodPut:
		var next config.Config
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
			return
		}
		if next.Hotkey != "" {
			if _, err := win32.ParseHotkey(next.Hotkey); err != nil {
				http.Error(w, fmt.Sprintf("invalid hotkey: %v", err), http.StatusBadRequest)
				return
			}
		}
		if err := s.store.Replace(next); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(s.store.Get())
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *SettingsServer) handleTestProvider(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var profile config.ProviderProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
		return
	}
	elapsed, err := s.router.TestConnection(r.Context(), profile)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":        false,
			"latencyMs": elapsed.Milliseconds(),
			"error":     err.Error(),
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":        true,
		"latencyMs": elapsed.Milliseconds(),
	})
}
