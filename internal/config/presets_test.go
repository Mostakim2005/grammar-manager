package config

import (
	"strings"
	"testing"
)

func TestDefaultPresetsAreComplete(t *testing.T) {
	presets := DefaultPresets()
	if len(presets) < 5 {
		t.Fatalf("expected at least 5 presets, got %d", len(presets))
	}
	seen := map[string]bool{}
	for _, p := range presets {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			t.Fatal("preset with empty name")
		}
		if seen[strings.ToLower(name)] {
			t.Fatalf("duplicate preset name %q", name)
		}
		seen[strings.ToLower(name)] = true
		if strings.TrimSpace(p.Instruction) == "" {
			t.Fatalf("preset %q has no instruction", p.Name)
		}
	}
	if !seen["proofread"] {
		t.Fatal("expected a Proofread preset")
	}
}

func TestDefaultConfigHasActivePreset(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.ActivePreset != "Proofread" {
		t.Fatalf("expected active preset Proofread, got %q", cfg.ActivePreset)
	}
	p := cfg.ActivePresetOrFirst()
	if p.Name != "Proofread" {
		t.Fatalf("expected resolved preset Proofread, got %q", p.Name)
	}
}

func TestResolvePresetFallsBackWhenUnknown(t *testing.T) {
	cfg := DefaultConfig()
	p, ok := cfg.ResolvePreset("ThisPresetDoesNotExist")
	if ok {
		t.Fatal("expected ok=false for unknown preset")
	}
	if p.Name != cfg.Presets[0].Name {
		t.Fatalf("expected fallback to first preset %q, got %q", cfg.Presets[0].Name, p.Name)
	}

	p, ok = cfg.ResolvePreset("  professional ")
	if !ok || p.Name != "Professional" {
		t.Fatalf("expected case/space-insensitive match, got %q ok=%v", p.Name, ok)
	}
}

func TestComposePresetPrompt(t *testing.T) {
	cfg := DefaultConfig()
	p := cfg.ActivePresetOrFirst()

	got := ComposePresetPrompt(p, cfg.SystemPrompt)
	if !strings.HasPrefix(got, strings.TrimSpace(p.Instruction)) {
		t.Fatalf("composed prompt should start with the preset instruction, got %q", got)
	}
	if !strings.Contains(got, "ERROR_TEXT_INCOMPATIBLE_WITH_REQUEST") {
		t.Fatal("composed prompt must carry the incompatible-text contract")
	}

	custom := "Only fix commas."
	if got := ComposePresetPrompt(p, custom); got != custom {
		t.Fatalf("custom system prompt should override the preset, got %q", got)
	}
}

func TestPresetRoundTripAndClone(t *testing.T) {
	path := t.TempDir() + "/config.json"
	cfg := DefaultConfig()
	cfg.ActivePreset = "Concise"
	cfg.Presets = append(cfg.Presets, Preset{Name: "Mine", Instruction: "Do the thing."})

	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := LoadOrDefault(path)
	if err != nil {
		t.Fatalf("LoadOrDefault: %v", err)
	}
	if loaded.ActivePreset != "Concise" {
		t.Fatalf("expected ActivePreset Concise, got %q", loaded.ActivePreset)
	}
	if p, ok := loaded.ResolvePreset("Mine"); !ok || p.Instruction != "Do the thing." {
		t.Fatalf("custom preset did not survive round trip: %+v ok=%v", p, ok)
	}

	clone := loaded.Clone()
	if len(clone.Presets) != len(loaded.Presets) {
		t.Fatal("clone dropped presets")
	}
	clone.Presets[0].Instruction = "mutated"
	if loaded.Presets[0].Instruction == "mutated" {
		t.Fatal("Clone must deep-copy the Presets slice")
	}
}
