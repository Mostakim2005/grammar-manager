package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Mostakim2005/grammar-manager/internal/config"
	"github.com/Mostakim2005/grammar-manager/internal/llm"
)

const testHost = "127.0.0.1:38471"

func newAuthedLoopbackRequest(srv *SettingsServer, method, target string, body *bytes.Reader) *http.Request {
	req := newLoopbackRequest(method, target, body)
	if srv != nil {
		req.Header.Set(AuthHeaderName, srv.Token())
	}
	return req
}
// newLoopbackRequest builds a request whose Host header points at the loopback
// settings server, matching what a real browser would send.
func newLoopbackRequest(method, target string, body *bytes.Reader) *http.Request {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, body)
	}
	req.Host = testHost
	return req
}

func TestSettingsServerConfigAndHealth(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	store := config.NewStore(cfgPath, config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})

	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	// GET /api/health
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newLoopbackRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/health, got %d", rec.Code)
	}

	// GET /api/config
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodGet, "/api/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from GET /api/config, got %d", rec.Code)
	}
	var got config.Config
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if got.Hotkey != "Ctrl+Alt+G" {
		t.Fatalf("expected default hotkey Ctrl+Alt+G, got %q", got.Hotkey)
	}

	// PUT /api/config with valid update
	got.DirectReplace = false
	got.Hotkey = "Ctrl+Shift+G"
	body, _ := json.Marshal(got)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from PUT /api/config, got %d (%s)", rec.Code, rec.Body.String())
	}
	if store.Get().DirectReplace != false || store.Get().Hotkey != "Ctrl+Shift+G" {
		t.Fatalf("store was not updated by PUT /api/config: %+v", store.Get())
	}

	// PUT /api/config with invalid hotkey returns 400
	got.Hotkey = "InvalidOnlyKey"
	badBody, _ := json.Marshal(got)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(badBody)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid hotkey, got %d", rec.Code)
	}
}

func TestSettingsServerRejectsNonLoopbackHost(t *testing.T) {
	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	req.Host = "attacker.example.com"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback Host, got %d", rec.Code)
	}
}

func TestSettingsServerRejectsCrossOriginWrite(t *testing.T) {
	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	before := store.Get().Hotkey
	payload, _ := json.Marshal(store.Get())
	req := newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(payload))
	req.Header.Set("Origin", "https://evil.example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin PUT, got %d", rec.Code)
	}
	if store.Get().Hotkey != before {
		t.Fatalf("config must not change on a rejected cross-origin write")
	}

	// A same-origin write is still allowed.
	req = newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(payload))
	req.Header.Set("Origin", "http://"+testHost)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for same-origin PUT, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestSettingsServerTestProvider(t *testing.T) {
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "OK"}},
			},
		})
	}))
	defer mockLLM.Close()

	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{Client: mockLLM.Client()})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	payload, _ := json.Marshal(config.ProviderProfile{
		Name:    "test",
		BaseURL: mockLLM.URL,
		Model:   "gpt-test",
		Timeout: 5,
	})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPost, "/api/test-provider", bytes.NewReader(payload)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /api/test-provider, got %d (%s)", rec.Code, rec.Body.String())
	}
	var res map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if ok, _ := res["ok"].(bool); !ok {
		t.Fatalf("expected ok=true, got %+v", res)
	}
}

func TestSettingsServerRejectsMissingToken(t *testing.T) {
	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/config"},
		{http.MethodPut, "/api/config"},
		{http.MethodPost, "/api/test-provider"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, newLoopbackRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s without token: expected 401, got %d", tc.method, tc.path, rec.Code)
		}
	}
}

func TestSettingsServerRejectsCrossSiteFetchHeader(t *testing.T) {
	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	payload, _ := json.Marshal(store.Get())
	req := newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(payload))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Sec-Fetch-Site=cross-site, got %d", rec.Code)
	}
}

func TestSettingsServerRedactsAndPreservesAPIKeys(t *testing.T) {
	var seenAuth string
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "OK"}},
			},
		})
	}))
	defer mockLLM.Close()

	cfg := config.DefaultConfig()
	cfg.Providers[0].APIKey = "super-secret-key"
	cfg.Providers[0].BaseURL = mockLLM.URL
	store := config.NewStore("", cfg)
	srv := NewSettingsServer(store, &llm.Router{Client: mockLLM.Client()})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	// GET returns redacted sentinel instead of plaintext secret.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodGet, "/api/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/config failed: %d", rec.Code)
	}
	var got config.Config
	_ = json.NewDecoder(rec.Body).Decode(&got)
	if got.Providers[0].APIKey != RedactedAPIKeySentinel {
		t.Fatalf("expected redacted sentinel, got %q", got.Providers[0].APIKey)
	}

	// TestConnection resolves sentinel back to stored key.
	testPayload, _ := json.Marshal(got.Providers[0])
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPost, "/api/test-provider", bytes.NewReader(testPayload)))
	if rec.Code != http.StatusOK || seenAuth != "Bearer super-secret-key" {
		t.Fatalf("expected stored key sent on test-provider, code=%d auth=%q", rec.Code, seenAuth)
	}

	// PUT with renamed provider keeping sentinel preserves stored key via unique BaseURL.
	got.Providers[0].Name = "renamed-gemini"
	putBody, _ := json.Marshal(got)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(putBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT rename failed: %d (%s)", rec.Code, rec.Body.String())
	}
	if store.Get().Providers[0].APIKey != "super-secret-key" {
		t.Fatalf("expected stored APIKey preserved across rename, got %q", store.Get().Providers[0].APIKey)
	}
}

func TestSettingsServerValidatesConfigPayload(t *testing.T) {
	store := config.NewStore("", config.DefaultConfig())
	srv := NewSettingsServer(store, &llm.Router{})
	handler, err := srv.Handler()
	if err != nil {
		t.Fatalf("Handler failed: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*config.Config)
	}{
		{"empty hotkey", func(c *config.Config) { c.Hotkey = "   " }},
		{"bad port low", func(c *config.Config) { c.SettingsPort = 80 }},
		{"bad provider url", func(c *config.Config) { c.Providers[0].BaseURL = "file:///etc/passwd" }},
		{"empty presets", func(c *config.Config) { c.Presets = nil }},
		{"duplicate preset", func(c *config.Config) { c.Presets = append(c.Presets, c.Presets[0]) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			tc.mutate(&cfg)
			body, _ := json.Marshal(cfg)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, newAuthedLoopbackRequest(srv, http.MethodPut, "/api/config", bytes.NewReader(body)))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d (%s)", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}
