package pipeline

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Mostakim2005/grammar-manager/internal/config"
	"github.com/Mostakim2005/grammar-manager/internal/llm"
	"github.com/Mostakim2005/grammar-manager/internal/win32"
)

// Runner serializes hotkey triggers so overlapping presses never corrupt the clipboard.
type Runner struct {
	mu          sync.Mutex
	lastRun     time.Time
	Debounce    time.Duration
	SettleDelay time.Duration
	OS          win32.OSBridge
	Router      *llm.Router
}

// HandleTrigger executes one grammar-fix cycle respecting DirectReplace, focus, and App Blocklist.
func (r *Runner) HandleTrigger(ctx context.Context, cfg config.Config) error {
	if !cfg.Enabled {
		return nil
	}
	if !r.mu.TryLock() {
		return nil
	}
	defer r.mu.Unlock()

	debounce := r.Debounce
	if debounce <= 0 {
		debounce = 400 * time.Millisecond
	}
	if !r.lastRun.IsZero() && time.Since(r.lastRun) < debounce {
		return nil
	}
	defer func() {
		r.lastRun = time.Now()
	}()

	if err := r.OS.WaitModifiersReleased(ctx); err != nil {
		if errors.Is(err, win32.ErrModifiersHeld) && cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Release hotkey keys and try again.")
		}
		return err
	}
	origHWND := r.OS.ForegroundWindow()
	procName, _ := r.OS.ForegroundProcessName()
	origClip, hadClip, snapErr := r.OS.SnapshotClipboardText()
	restoreIfSafe := func(changed bool) {
		if snapErr == nil && changed && hadClip {
			_ = r.OS.RestoreClipboardText(origClip, hadClip)
		}
	}

	selected, changed, err := r.OS.CopySelection(ctx)
	if err != nil {
		restoreIfSafe(changed)
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Copy failed (admin window?): "+err.Error())
		}
		return err
	}
	if !changed || strings.TrimSpace(selected) == "" {
		restoreIfSafe(changed)
		return nil
	}

	preset := cfg.ActivePresetOrFirst()
	sysPromptOverride := cfg.SystemPrompt
	if cfg.ShowPresetPopup {
		names := make([]string, len(cfg.Presets))
		for i, p := range cfg.Presets {
			names[i] = p.Name
		}
		chosen, ok, popErr := r.OS.SelectPresetPopup(ctx, names, preset.Name)
		if popErr != nil || !ok {
			restoreIfSafe(changed)
			return popErr
		}
		preset, _ = cfg.ResolvePreset(chosen)
		if !strings.EqualFold(preset.Name, "Custom") {
			sysPromptOverride = ""
		}
	}

	effCfg := cfg
	effCfg.SystemPrompt = config.ComposePresetPrompt(preset, sysPromptOverride)

	fixed, _, err := r.Router.FixGrammar(ctx, effCfg, selected)
	if err != nil {
		restoreIfSafe(changed)
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Fix failed: "+err.Error())
		}
		return err
	}

	if err := r.OS.WriteClipboardText(fixed); err != nil {
		restoreIfSafe(changed)
		return err
	}

	// Safe clipboard-only mode when toggled off OR when foreground app is blocklisted.
	if !cfg.DirectReplace || cfg.IsBlocklisted(procName) {
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Fixed text copied to clipboard.")
		}
		return nil
	}

	if cfg.ShowPresetPopup {
		_ = r.OS.FocusWindow(ctx, origHWND)
	}
	if origHWND != 0 && r.OS.ForegroundWindow() != origHWND {
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Window focus changed — fixed text copied to clipboard.")
		}
		return nil
	}

	if err := r.OS.WaitModifiersReleased(ctx); err != nil {
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Modifiers held — fixed text copied to clipboard.")
		}
		return nil
	}

	if err := r.OS.PasteClipboard(); err != nil {
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Auto-paste blocked — fixed text copied to clipboard.")
		}
		return err
	}
	settle := r.SettleDelay
	if settle <= 0 {
		settle = 120 * time.Millisecond
	}
	time.Sleep(settle)
	if snapErr == nil && hadClip {
		return r.OS.RestoreClipboardText(origClip, hadClip)
	}
	return nil
}
