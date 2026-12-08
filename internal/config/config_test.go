package config

import (
	"path/filepath"
	"testing"
)

func TestConfigRoundTripAndBlocklist(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "config.json")
	orig := DefaultConfig()
	orig.DirectReplace = false

	if err := Save(tmp, orig); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	loaded, err := LoadOrDefault(tmp)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}
	if loaded.DirectReplace != false {
		t.Fatalf("expected DirectReplace=false, got true")
	}
	if !loaded.IsBlocklisted("windowsterminal.exe") {
		t.Fatalf("expected case-insensitive blocklist match for WindowsTerminal.exe")
	}
	if loaded.IsBlocklisted("notepad.exe") {
		t.Fatalf("did not expect notepad.exe to be blocklisted")
	}
}

func TestConfigNormalizeRestoresEmptyPresetsAndPort(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Presets = nil
	cfg.ActivePreset = "MissingPreset"
	cfg.SettingsPort = 80

	norm := cfg.Normalize()
	if len(norm.Presets) != len(DefaultPresets()) {
		t.Fatalf("expected DefaultPresets restored, got %d", len(norm.Presets))
	}
	if norm.ActivePreset != norm.Presets[0].Name {
		t.Fatalf("expected ActivePreset %q, got %q", norm.Presets[0].Name, norm.ActivePreset)
	}
	if norm.SettingsPort != 38471 {
		t.Fatalf("expected SettingsPort 38471, got %d", norm.SettingsPort)
	}

	cfg.SettingsPort = 70000
	norm2 := cfg.Normalize()
	if norm2.SettingsPort != 38471 {
		t.Fatalf("expected out-of-range SettingsPort reset to 38471, got %d", norm2.SettingsPort)
	}
}
