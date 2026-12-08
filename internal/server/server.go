package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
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

const (
	// RedactedAPIKeySentinel masks persisted API keys in GET /api/config responses.
	RedactedAPIKeySentinel = "__GM_REDACTED__"
	// AuthHeaderName carries the per-process loopback session token on /api/* requests.
	AuthHeaderName            = "X-GM-Token"
	maxRequestBodyBytes int64 = 1 << 20
)

// SettingsServer serves the embedded localhost UI and JSON config API.
type SettingsServer struct {
	mu     sync.Mutex
	store  *config.Store
	router *llm.Router
	srv    *http.Server
	url    string
	token  string
}

// NewSettingsServer wires the localhost HTTP server to a live config.Store and llm.Router.
func NewSettingsServer(store *config.Store, router *llm.Router) *SettingsServer {
	if router == nil {
		router = &llm.Router{}
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		// Fallback should never trigger on modern OSes; keeps token non-empty.
		copy(raw[:], []byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	}
	return &SettingsServer{
		store:  store,
		router: router,
		token:  hex.EncodeToString(raw[:]),
	}
}

// Token returns the per-process loopback authentication token.
func (s *SettingsServer) Token() string {
	return s.token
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

// requireLoopback rejects requests whose Host is not a loopback name, sets strict
// security headers, and blocks cross-site writes.
func requireLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "host not allowed", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if secSite := r.Header.Get("Sec-Fetch-Site"); secSite != "" && secSite != "same-origin" && secSite != "none" {
				http.Error(w, "cross-site request rejected", http.StatusForbidden)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && !originMatchesHost(origin, r.Host) {
				http.Error(w, "cross-origin request rejected", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'")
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
	s.url = fmt.Sprintf("http://%s/#token=%s", ln.Addr().String(), s.token)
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

func (s *SettingsServer) authorizeAPI(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Cache-Control", "no-store")
	got := r.Header.Get(AuthHeaderName)
	if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	return true
}

func redactConfig(cfg config.Config) config.Config {
	out := cfg.Clone()
	for i := range out.Providers {
		if out.Providers[i].APIKey != "" {
			out.Providers[i].APIKey = RedactedAPIKeySentinel
		}
	}
	return out
}

func resolveRedactedKey(profile config.ProviderProfile, existing config.Config) string {
	targetName := strings.TrimSpace(profile.Name)
	for _, p := range existing.Providers {
		if strings.TrimSpace(p.Name) == targetName && p.APIKey != "" {
			return p.APIKey
		}
	}
	targetURL := strings.TrimRight(strings.TrimSpace(profile.BaseURL), "/")
	if targetURL == "" {
		return ""
	}
	var matched []string
	for _, p := range existing.Providers {
		if strings.TrimRight(strings.TrimSpace(p.BaseURL), "/") == targetURL && p.APIKey != "" {
			matched = append(matched, p.APIKey)
		}
	}
	if len(matched) == 1 {
		return matched[0]
	}
	return ""
}

func validateConfigPayload(next config.Config) error {
	if strings.TrimSpace(next.Hotkey) == "" {
		return fmt.Errorf("hotkey is required")
	}
	if _, err := win32.ParseHotkey(next.Hotkey); err != nil {
		return fmt.Errorf("invalid hotkey: %w", err)
	}
	if next.SettingsPort < 1024 || next.SettingsPort > 65535 {
		return fmt.Errorf("settingsPort must be between 1024 and 65535")
	}
	for _, p := range next.Providers {
		if err := llm.ValidateBaseURL(p.BaseURL); err != nil {
			return fmt.Errorf("provider %q: %w", p.Name, err)
		}
	}
	if len(next.Presets) == 0 {
		return fmt.Errorf("at least one preset is required")
	}
	seenPresets := make(map[string]bool, len(next.Presets))
	for _, p := range next.Presets {
		key := strings.ToLower(strings.TrimSpace(p.Name))
		if key == "" {
			return fmt.Errorf("preset name cannot be empty")
		}
		if seenPresets[key] {
			return fmt.Errorf("duplicate preset name %q", p.Name)
		}
		seenPresets[key] = true
	}
	return nil
}

func (s *SettingsServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *SettingsServer) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if !s.authorizeAPI(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(redactConfig(s.store.Get()))
	case http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
		var next config.Config
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
			return
		}
		if err := validateConfigPayload(next); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		existing := s.store.Get()
		for i := range next.Providers {
			if next.Providers[i].APIKey == RedactedAPIKeySentinel {
				next.Providers[i].APIKey = resolveRedactedKey(next.Providers[i], existing)
			}
		}
		if err := s.store.Replace(next); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(redactConfig(s.store.Get()))
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *SettingsServer) handleTestProvider(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if !s.authorizeAPI(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var profile config.ProviderProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		http.Error(w, fmt.Sprintf("invalid json: %v", err), http.StatusBadRequest)
		return
	}
	if err := llm.ValidateBaseURL(profile.BaseURL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if profile.APIKey == RedactedAPIKeySentinel {
		profile.APIKey = resolveRedactedKey(profile, s.store.Get())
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
