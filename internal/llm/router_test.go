package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

func TestRouterFallback(t *testing.T) {
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusServiceUnavailable)
	}))
	defer failing.Close()

	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "Corrected sentence."}},
			},
		})
	}))
	defer healthy.Close()

	cfg := config.DefaultConfig()
	cfg.ActiveProvider = "primary"
	cfg.FallbackOrder = []string{"primary", "backup"}
	cfg.Providers = []config.ProviderProfile{
		{Name: "primary", BaseURL: failing.URL, Model: "m1", Timeout: 5},
		{Name: "backup", BaseURL: healthy.URL, Model: "m2", Timeout: 5},
	}

	router := &Router{Client: healthy.Client()}
	got, used, err := router.FixGrammar(context.Background(), cfg, "corrected sentnce")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if used != "backup" || got != "Corrected sentence." {
		t.Fatalf("expected backup/'Corrected sentence.', got %s/%q", used, got)
	}
}

func TestRouterIncompatibleSentinel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": incompatibleSentinel}},
			},
		})
	}))
	defer srv.Close()

	cfg := config.DefaultConfig()
	cfg.ActiveProvider = "primary"
	cfg.FallbackOrder = []string{"primary"}
	cfg.Providers = []config.ProviderProfile{
		{Name: "primary", BaseURL: srv.URL, Model: "m1", Timeout: 5},
	}

	router := &Router{Client: srv.Client()}
	_, _, err := router.FixGrammar(context.Background(), cfg, "asdfghjkl")
	if !errors.Is(err, ErrIncompatibleText) {
		t.Fatalf("expected ErrIncompatibleText, got %v", err)
	}
}

func TestRouterTestConnection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "OK"}},
			},
		})
	}))
	defer srv.Close()

	router := &Router{Client: srv.Client()}
	_, err := router.TestConnection(context.Background(), config.ProviderProfile{
		Name:    "test",
		BaseURL: srv.URL,
		Model:   "m1",
		Timeout: 5,
	})
	if err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}
}

func TestRouterRejectsInvalidScheme(t *testing.T) {
	router := &Router{}
	_, err := router.TestConnection(context.Background(), config.ProviderProfile{
		Name:    "bad",
		BaseURL: "file:///etc/passwd",
		Model:   "m1",
	})
	if err == nil {
		t.Fatal("expected error for file:// scheme")
	}
	if err := ValidateBaseURL("ftp://example.com/v1"); err == nil {
		t.Fatal("expected error for ftp:// scheme")
	}
	if err := ValidateBaseURL("https://api.example.com/v1"); err != nil {
		t.Fatalf("unexpected error for valid https URL: %v", err)
	}
}

func TestRouterStaleActiveProviderFallsBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "Fixed."}},
			},
		})
	}))
	defer srv.Close()

	cfg := config.DefaultConfig()
	cfg.ActiveProvider = "deleted-provider"
	cfg.FallbackOrder = []string{"also-missing"}
	cfg.Providers = []config.ProviderProfile{
		{Name: "available", BaseURL: srv.URL, Model: "m1", Timeout: 5},
	}

	router := &Router{Client: srv.Client()}
	got, used, err := router.FixGrammar(context.Background(), cfg, "fixd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if used != "available" || got != "Fixed." {
		t.Fatalf("expected available/'Fixed.', got %s/%q", used, got)
	}
}

func TestRouterBlocksCrossHostRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("redirect target should never be reached across hosts")
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/v1/chat/completions", http.StatusFound)
	}))
	defer redirector.Close()

	router := &Router{}
	_, err := router.TestConnection(context.Background(), config.ProviderProfile{
		Name:    "redir",
		BaseURL: redirector.URL,
		APIKey:  "secret-token",
		Model:   "m1",
		Timeout: 5,
	})
	if err == nil || !strings.Contains(err.Error(), "cross-host redirect") {
		t.Fatalf("expected cross-host redirect error, got %v", err)
	}
}
