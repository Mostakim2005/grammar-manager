package pipeline

import (
	"context"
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

// HandleTrigger executes one grammar-fix cycle respecting DirectReplace and App Blocklist.
func (r *Runner) HandleTrigger(ctx context.Context, cfg config.Config) error {
	if !cfg.Enabled {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	debounce := r.Debounce
	if debounce <= 0 {
		debounce = 400 * time.Millisecond
	}
	if !r.lastRun.IsZero() && time.Since(r.lastRun) < debounce {
		return nil
	}
	r.lastRun = time.Now()

	if err := r.OS.WaitModifiersReleased(ctx); err != nil {
		return err
	}
	procName, _ := r.OS.ForegroundProcessName()
	origClip, hadClip, _ := r.OS.SnapshotClipboardText()

	selected, err := r.OS.CopySelection(ctx)
	if err != nil || selected == "" {
		_ = r.OS.RestoreClipboardText(origClip, hadClip)
		return err
	}

	preset := cfg.ActivePresetOrFirst()
	effCfg := cfg
	effCfg.SystemPrompt = config.ComposePresetPrompt(preset, cfg.SystemPrompt)

	fixed, _, err := r.Router.FixGrammar(ctx, effCfg, selected)
	if err != nil {
		_ = r.OS.RestoreClipboardText(origClip, hadClip)
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Fix failed: "+err.Error())
		}
		return err
	}

	if err := r.OS.WriteClipboardText(fixed); err != nil {
		return err
	}

	// Safe clipboard-only mode when toggled off OR when foreground app is blocklisted.
	if !cfg.DirectReplace || cfg.IsBlocklisted(procName) {
		if cfg.ShowToasts {
			_ = r.OS.ShowToast("Grammar Manager", "Fixed text copied to clipboard.")
		}
		return nil
	}

	if err := r.OS.PasteClipboard(); err != nil {
		return err
	}
	settle := r.SettleDelay
	if settle <= 0 {
		settle = 120 * time.Millisecond
	}
	time.Sleep(settle)
	return r.OS.RestoreClipboardText(origClip, hadClip)
}
