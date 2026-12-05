package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Mostakim2005/grammar-manager/internal/config"
	"github.com/Mostakim2005/grammar-manager/internal/llm"
)

type mockOS struct {
	foreground   string
	clipboard    string
	hadClipboard bool
	selected     string
	copyErr      error
	pasted       bool
	restored     bool
	restoredText string
	restoredHad  bool
	toastTitle   string
	toastMessage string
	waitCalls    int
	writeHistory []string
}

func (m *mockOS) WaitModifiersReleased(ctx context.Context) error {
	m.waitCalls++
	return nil
}

func (m *mockOS) ForegroundProcessName() (string, error) {
	return m.foreground, nil
}

func (m *mockOS) SnapshotClipboardText() (string, bool, error) {
	return m.clipboard, m.hadClipboard, nil
}

func (m *mockOS) RestoreClipboardText(text string, hadText bool) error {
	m.restored = true
	m.restoredText = text
	m.restoredHad = hadText
	m.clipboard = text
	m.hadClipboard = hadText
	return nil
}

func (m *mockOS) CopySelection(ctx context.Context) (string, error) {
	if m.copyErr != nil {
		return "", m.copyErr
	}
	return m.selected, nil
}

func (m *mockOS) WriteClipboardText(text string) error {
	m.clipboard = text
	m.hadClipboard = true
	m.writeHistory = append(m.writeHistory, text)
	return nil
}

func (m *mockOS) PasteClipboard() error {
	m.pasted = true
	return nil
}

func (m *mockOS) ShowToast(title, message string) error {
	m.toastTitle = title
	m.toastMessage = message
	return nil
}

func newTestLLMServer(t *testing.T, status int, reply string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != http.StatusOK {
			http.Error(w, "upstream error", status)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": reply}},
			},
		})
	}))
}

func newTestConfig(baseURL string) config.Config {
	cfg := config.DefaultConfig()
	cfg.ActiveProvider = "mock"
	cfg.FallbackOrder = []string{"mock"}
	cfg.Providers = []config.ProviderProfile{
		{Name: "mock", BaseURL: baseURL, Model: "test-model", Timeout: 5},
	}
	return cfg
}

func TestHandleTriggerDirectReplaceAndRestore(t *testing.T) {
	srv := newTestLLMServer(t, http.StatusOK, "This is fixed.")
	defer srv.Close()

	osMock := &mockOS{
		foreground:   "notepad.exe",
		clipboard:    "original clipboard",
		hadClipboard: true,
		selected:     "This are fix.",
	}
	runner := &Runner{
		Debounce:    50 * time.Millisecond,
		SettleDelay: time.Millisecond,
		OS:          osMock,
		Router:      &llm.Router{Client: srv.Client()},
	}

	if err := runner.HandleTrigger(context.Background(), newTestConfig(srv.URL)); err != nil {
		t.Fatalf("HandleTrigger returned error: %v", err)
	}
	if osMock.waitCalls != 1 {
		t.Fatalf("expected WaitModifiersReleased called once, got %d", osMock.waitCalls)
	}
	if !osMock.pasted {
		t.Fatalf("expected PasteClipboard to be called in DirectReplace mode")
	}
	if !osMock.restored || osMock.restoredText != "original clipboard" || !osMock.restoredHad {
		t.Fatalf("expected original clipboard restored, got restored=%v text=%q had=%v", osMock.restored, osMock.restoredText, osMock.restoredHad)
	}
	if len(osMock.writeHistory) == 0 || osMock.writeHistory[0] != "This is fixed." {
		t.Fatalf("expected fixed text written to clipboard, got %v", osMock.writeHistory)
	}
}

func TestHandleTriggerBlocklistFallsBackToClipboardOnly(t *testing.T) {
	srv := newTestLLMServer(t, http.StatusOK, "Clean terminal text.")
	defer srv.Close()

	osMock := &mockOS{
		foreground:   "WindowsTerminal.exe",
		clipboard:    "old",
		hadClipboard: true,
		selected:     "clean terminal txt",
	}
	runner := &Runner{
		Debounce:    50 * time.Millisecond,
		SettleDelay: time.Millisecond,
		OS:          osMock,
		Router:      &llm.Router{Client: srv.Client()},
	}

	if err := runner.HandleTrigger(context.Background(), newTestConfig(srv.URL)); err != nil {
		t.Fatalf("HandleTrigger returned error: %v", err)
	}
	if osMock.pasted {
		t.Fatalf("expected no PasteClipboard for blocklisted app")
	}
	if osMock.restored {
		t.Fatalf("expected clipboard to keep fixed text rather than restoring original")
	}
	if osMock.clipboard != "Clean terminal text." {
		t.Fatalf("expected clipboard to hold fixed text, got %q", osMock.clipboard)
	}
	if osMock.toastMessage == "" {
		t.Fatalf("expected toast notification in clipboard-only fallback")
	}
}

func TestHandleTriggerLLMErrorRestoresClipboard(t *testing.T) {
	srv := newTestLLMServer(t, http.StatusServiceUnavailable, "")
	defer srv.Close()

	osMock := &mockOS{
		foreground:   "notepad.exe",
		clipboard:    "keep me safe",
		hadClipboard: true,
		selected:     "broken grammar",
	}
	runner := &Runner{
		Debounce:    50 * time.Millisecond,
		SettleDelay: time.Millisecond,
		OS:          osMock,
		Router:      &llm.Router{Client: srv.Client()},
	}

	err := runner.HandleTrigger(context.Background(), newTestConfig(srv.URL))
	if err == nil {
		t.Fatalf("expected error when LLM fails")
	}
	if osMock.pasted {
		t.Fatalf("must not paste on LLM error")
	}
	if !osMock.restored || osMock.clipboard != "keep me safe" {
		t.Fatalf("expected original clipboard restored on error, got %q", osMock.clipboard)
	}
	if !strings.Contains(osMock.toastMessage, "Fix failed") {
		t.Fatalf("expected failure toast, got %q", osMock.toastMessage)
	}
}

func TestHandleTriggerUsesActivePreset(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"role": "assistant", "content": "Tightened."}},
			},
		})
	}))
	defer srv.Close()

	osMock := &mockOS{
		foreground:   "notepad.exe",
		clipboard:    "orig",
		hadClipboard: true,
		selected:     "wordy passage",
	}
	runner := &Runner{
		Debounce:    50 * time.Millisecond,
		SettleDelay: time.Millisecond,
		OS:          osMock,
		Router:      &llm.Router{Client: srv.Client()},
	}

	cfg := newTestConfig(srv.URL)
	cfg.ActivePreset = "Concise"
	if err := runner.HandleTrigger(context.Background(), cfg); err != nil {
		t.Fatalf("HandleTrigger: %v", err)
	}

	msgs, _ := captured["messages"].([]any)
	if len(msgs) < 2 {
		t.Fatalf("expected system+user messages, got %v", captured)
	}
	system, _ := msgs[0].(map[string]any)["content"].(string)
	concise, _ := cfg.ResolvePreset("Concise")
	if !strings.HasPrefix(system, strings.TrimSpace(concise.Instruction)) {
		t.Fatalf("system prompt should carry the Concise preset, got %q", system)
	}
	if strings.Contains(system, "Correct spelling, grammar, and punctuation errors") {
		t.Fatal("system prompt must not carry the Proofread preset")
	}

	user, _ := msgs[1].(map[string]any)["content"].(string)
	if user != "wordy passage" {
		t.Fatalf("user message should be the raw selection, got %q", user)
	}
}

func TestHandleTriggerDebounceAndDisabled(t *testing.T) {
	srv := newTestLLMServer(t, http.StatusOK, "Fixed.")
	defer srv.Close()

	osMock := &mockOS{
		foreground:   "notepad.exe",
		clipboard:    "orig",
		hadClipboard: true,
		selected:     "fix",
	}
	runner := &Runner{
		Debounce:    500 * time.Millisecond,
		SettleDelay: time.Millisecond,
		OS:          osMock,
		Router:      &llm.Router{Client: srv.Client()},
	}

	cfg := newTestConfig(srv.URL)
	cfg.Enabled = false
	if err := runner.HandleTrigger(context.Background(), cfg); err != nil {
		t.Fatalf("unexpected error when disabled: %v", err)
	}
	if osMock.waitCalls != 0 {
		t.Fatalf("disabled config must not invoke OSBridge")
	}

	cfg.Enabled = true
	if err := runner.HandleTrigger(context.Background(), cfg); err != nil {
		t.Fatalf("first trigger failed: %v", err)
	}
	// Immediate second trigger should be debounced.
	if err := runner.HandleTrigger(context.Background(), cfg); err != nil {
		t.Fatalf("debounced trigger returned error: %v", err)
	}
	if osMock.waitCalls != 1 {
		t.Fatalf("expected second rapid trigger to be debounced, waitCalls=%d", osMock.waitCalls)
	}
}
