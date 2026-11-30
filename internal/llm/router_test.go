package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
