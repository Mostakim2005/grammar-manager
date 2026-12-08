package config

import (
	"fmt"
	"path/filepath"
	"sync"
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

func TestStoreConcurrentReplaceAndUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := NewStore(path, DefaultConfig())

	const workers = 6
	const iters = 15
	var wg sync.WaitGroup
	errs := make(chan error, workers*iters)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				if (id+i)%2 == 0 {
					next := DefaultConfig()
					next.Hotkey = fmt.Sprintf("Ctrl+Alt+%c", 'A'+rune((id+i)%26))
					if err := store.Replace(next); err != nil {
						errs <- err
					}
				} else {
					if _, err := store.Update(func(c *Config) {
						c.ShowToasts = !c.ShowToasts
						c.ShowPresetPopup = (i%2 == 0)
					}); err != nil {
						errs <- err
					}
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent store write error: %v", err)
	}

	mem := store.Get()
	disk, err := LoadOrDefault(path)
	if err != nil {
		t.Fatalf("LoadOrDefault failed: %v", err)
	}
	if mem.Hotkey != disk.Hotkey || mem.ShowToasts != disk.ShowToasts || mem.ShowPresetPopup != disk.ShowPresetPopup {
		t.Fatalf("memory/disk divergence: mem=%+v disk=%+v", mem, disk)
	}
}
