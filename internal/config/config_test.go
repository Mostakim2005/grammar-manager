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
