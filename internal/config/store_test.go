package config

import (
	"path/filepath"
	"testing"
)

func TestStoreUpdatePersistsAndNotifies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := NewStore(path, DefaultConfig())

	var notified Config
	store.Subscribe(func(c Config) {
		notified = c
	})

	updated, err := store.Update(func(c *Config) {
		c.Enabled = false
		c.DirectReplace = false
		c.ActiveProvider = "local-ollama"
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Enabled || updated.DirectReplace || updated.ActiveProvider != "local-ollama" {
		t.Fatalf("unexpected updated config: %+v", updated)
	}
	if notified.ActiveProvider != "local-ollama" || notified.Enabled {
		t.Fatalf("subscriber did not receive updated config: %+v", notified)
	}

	reloaded, err := LoadOrDefault(path)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}
	if reloaded.ActiveProvider != "local-ollama" || reloaded.Enabled || reloaded.DirectReplace {
		t.Fatalf("persisted config mismatch: %+v", reloaded)
	}
}
