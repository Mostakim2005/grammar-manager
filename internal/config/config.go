package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const DefaultSystemPrompt = "You are a strict grammar and clarity copy-editor. Return ONLY the corrected text with no explanations, quotes, markdown wrappers, or conversational filler. Preserve the original meaning, tone, and formatting."

// ResponseContract is appended to every preset so replies stay paste-ready.
const ResponseContract = " Reply with the rewritten passage alone: no preamble, no surrounding quotation marks, no commentary. Match the language of the input. If the passage cannot be rewritten as asked, reply with exactly ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST and nothing else."

// Preset is a named rewrite instruction selectable from the tray or settings UI.
type Preset struct {
	Name        string `json:"name"`
	Instruction string `json:"instruction"`
	Hotkey      string `json:"hotkey,omitempty"`
}

// DefaultPresets returns the built-in rewrite modes in display order.
func DefaultPresets() []Preset {
	return []Preset{
		{
			Name:        "Proofread",
			Instruction: "Correct spelling, grammar, and punctuation errors in the passage. Leave wording, tone, and structure untouched wherever they are already acceptable. Do not add, remove, or reorder content.",
			Hotkey:      "Ctrl+Alt+G",
		},
		{
			Name:        "Rewrite",
			Instruction: "Rephrase the passage so it reads more naturally while keeping its meaning intact. Prefer clearer sentence order and plainer wording over literal substitution.",
		},
		{
			Name:        "Friendly",
			Instruction: "Re-express the passage in a warm, approachable voice. Lighten stiff phrasing and soften directives, but keep every fact and request the original made.",
		},
		{
			Name:        "Professional",
			Instruction: "Re-express the passage in a professional register: precise, neutral, and free of casual filler and slang. Preserve the author's meaning and approximate length.",
		},
		{
			Name:        "Concise",
			Instruction: "Tighten the passage so it says the same thing in fewer words. Remove redundancy, hedging, and throat-clearing. Never drop a distinct fact or requirement.",
		},
		{
			Name:        "Summarize",
			Instruction: "Summarize the passage in a few sentences that cover every key point. Use short paragraphs or bullets where that genuinely aids reading, and avoid repeating yourself.",
		},
		{
			Name:        "Key Points",
			Instruction: "Extract the passage's key points as a short bulleted list. Each bullet should carry one distinct idea, stated plainly rather than restating the source verbatim.",
		},
		{
			Name:        "Table",
			Instruction: "Convert the passage into a Markdown table. Infer sensible column headings from the content, and leave cells empty rather than inventing values.",
		},
		{
			Name:        "Custom",
			Instruction: "Apply the rewrite described by the user to the passage. Change only what that description asks for and leave everything else as it stands.",
		},
	}
}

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
	Presets          []Preset          `json:"presets"`
	ActivePreset     string            `json:"activePreset"`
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
		Presets:          DefaultPresets(),
		ActivePreset:     "Proofread",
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
	if c.Presets != nil {
		out.Presets = append([]Preset(nil), c.Presets...)
	}
	return out
}

// ResolvePreset returns the named preset, falling back to the first preset when
// the configured name is unknown, so a stale config file cannot break the daemon.
func (c Config) ResolvePreset(name string) (Preset, bool) {
	target := strings.TrimSpace(name)
	for _, p := range c.Presets {
		if strings.EqualFold(strings.TrimSpace(p.Name), target) {
			return p, true
		}
	}
	if len(c.Presets) > 0 {
		return c.Presets[0], false
	}
	return Preset{Name: "Proofread", Instruction: DefaultSystemPrompt}, false
}

// ActivePresetOrFirst resolves the configured active preset.
func (c Config) ActivePresetOrFirst() Preset {
	p, _ := c.ResolvePreset(c.ActivePreset)
	return p
}

// ComposePresetPrompt builds the system prompt for a preset. A user-customised
// system prompt overrides the preset instruction so manual edits always win.
func ComposePresetPrompt(p Preset, userSystemPrompt string) string {
	base := strings.TrimSpace(p.Instruction)
	if base == "" {
		base = DefaultSystemPrompt
	}
	if custom := strings.TrimSpace(userSystemPrompt); custom != "" && custom != DefaultSystemPrompt {
		return custom
	}
	return base + ResponseContract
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
