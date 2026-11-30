package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const DefaultSystemPrompt = "You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting."

// ProviderProfile defines one OpenAI-compatible LLM endpoint.
type ProviderProfile struct {
	Name    string `json:"name"`
	BaseURL string `json:"baseUrl"`
	APIKey  string `json:"apiKey"`
	Model   string `json:"model"`
	Timeout int    `json:"timeoutSeconds"`
}

// Config holds persisted user settings and live tray-toggleable flags.
type Config struct {
	Enabled          bool              `json:"enabled"`
	DirectReplace    bool              `json:"directReplace"`
	Hotkey           string            `json:"hotkey"`
	ActiveProvider   string            `json:"activeProvider"`
	FallbackOrder    []string          `json:"fallbackOrder"`
	Providers        []ProviderProfile `json:"providers"`
	BlocklistApps    []string          `json:"blocklistApps"`
	SystemPrompt     string            `json:"systemPrompt"`
	SettingsPort     int               `json:"settingsPort"`
	ShowToasts       bool              `json:"showToasts"`
	StartWithWindows bool              `json:"startWithWindows"`
}

// DefaultConfig returns sensible starter defaults.
func DefaultConfig() Config {
	return Config{
		Enabled:        true,
		DirectReplace:  true,
		Hotkey:         "Ctrl+Alt+G",
		ActiveProvider: "gemini-openai",
		FallbackOrder:  []string{"gemini-openai", "local-ollama"},
		Providers: []ProviderProfile{
			{
				Name:    "gemini-openai",
				BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai",
				APIKey:  "",
				Model:   "gemini-2.5-flash",
				Timeout: 15,
			},
			{
				Name:    "local-ollama",
				BaseURL: "http://127.0.0.1:11434/v1",
				APIKey:  "ollama",
				Model:   "llama3.2",
				Timeout: 20,
			},
		},
		BlocklistApps: []string{
			"WindowsTerminal.exe",
			"Code.exe",
			"pwsh.exe",
			"powershell.exe",
			"cmd.exe",
		},
		SystemPrompt:     DefaultSystemPrompt,
		SettingsPort:     38471,
		ShowToasts:       true,
		StartWithWindows: false,
	}
}

// Clone returns a deep copy of Config so callers cannot mutate shared slices.
func (c Config) Clone() Config {
	out := c
	if c.FallbackOrder != nil {
		out.FallbackOrder = append([]string(nil), c.FallbackOrder...)
	}
	if c.Providers != nil {
		out.Providers = append([]ProviderProfile(nil), c.Providers...)
	}
	if c.BlocklistApps != nil {
		out.BlocklistApps = append([]string(nil), c.BlocklistApps...)
	}
	return out
}

// DefaultPath returns %APPDATA%\GrammarManager\config.json (or local fallback).
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "config.json"
	}
	return filepath.Join(dir, "GrammarManager", "config.json")
}

// LoadOrDefault reads config from path, returning DefaultConfig if absent.
func LoadOrDefault(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return Config{}, err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Save writes config atomically as UTF-8 JSON.
func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// IsBlocklisted checks whether an executable name should use clipboard-only mode.
func (c Config) IsBlocklisted(exeName string) bool {
	target := strings.ToLower(strings.TrimSpace(exeName))
	for _, app := range c.BlocklistApps {
		if strings.ToLower(strings.TrimSpace(app)) == target {
			return true
		}
	}
	return false
}
