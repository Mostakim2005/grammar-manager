package win32

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrModifiersHeld indicates modifier keys stayed physically pressed past the release timeout.
var ErrModifiersHeld = errors.New("hotkey modifier keys remained held past timeout")

// Win32 RegisterHotKey modifier flags.
const (
	ModAlt      uint32 = 0x0001
	ModControl  uint32 = 0x0002
	ModShift    uint32 = 0x0004
	ModWin      uint32 = 0x0008
	ModNoRepeat uint32 = 0x4000
)

// HotkeySpec holds parsed Win32 modifier flags and virtual-key code.
type HotkeySpec struct {
	Modifiers uint32
	Key       uint32
}

// OSBridge abstracts Windows-specific Win32 syscalls so the pipeline is unit-testable.
type OSBridge interface {
	WaitModifiersReleased(ctx context.Context) error
	ForegroundProcessName() (string, error)
	ForegroundWindow() uintptr
	FocusWindow(ctx context.Context, hwnd uintptr) bool
	SnapshotClipboardText() (string, bool, error)
	RestoreClipboardText(text string, hadText bool) error
	CopySelection(ctx context.Context) (text string, changed bool, err error)
	WriteClipboardText(text string) error
	PasteClipboard() error
	SelectPresetPopup(ctx context.Context, presetNames []string, activePreset string) (selected string, ok bool, err error)
	ShowToast(title, message string) error
}

// HotkeyListener manages global hotkey registration and live re-binding.
type HotkeyListener interface {
	Start(hotkey string, onTrigger func()) error
	UpdateHotkey(hotkey string) error
	Stop() error
}

// ParseHotkey parses strings like "Ctrl+Alt+G" or "Ctrl+Shift+F9" into Win32 flags.
func ParseHotkey(spec string) (HotkeySpec, error) {
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return HotkeySpec{}, fmt.Errorf("empty hotkey")
	}
	parts := strings.Split(trimmed, "+")
	var out HotkeySpec
	for _, raw := range parts {
		token := strings.ToUpper(strings.TrimSpace(raw))
		if token == "" {
			return HotkeySpec{}, fmt.Errorf("invalid hotkey %q: empty token", spec)
		}
		switch token {
		case "CTRL", "CONTROL":
			out.Modifiers |= ModControl
		case "ALT":
			out.Modifiers |= ModAlt
		case "SHIFT":
			out.Modifiers |= ModShift
		case "WIN", "SUPER", "META":
			out.Modifiers |= ModWin
		default:
			if out.Key != 0 {
				return HotkeySpec{}, fmt.Errorf("invalid hotkey %q: multiple non-modifier keys", spec)
			}
			vk, ok := lookupVirtualKey(token)
			if !ok {
				return HotkeySpec{}, fmt.Errorf("invalid hotkey %q: unknown key %q", spec, raw)
			}
			out.Key = vk
		}
	}
	if out.Modifiers == 0 {
		return HotkeySpec{}, fmt.Errorf("invalid hotkey %q: at least one modifier is required", spec)
	}
	if out.Key == 0 {
		return HotkeySpec{}, fmt.Errorf("invalid hotkey %q: trigger key is required", spec)
	}
	return out, nil
}

func lookupVirtualKey(token string) (uint32, bool) {
	if len(token) == 1 {
		ch := token[0]
		if ch >= 'A' && ch <= 'Z' {
			return uint32(ch), true
		}
		if ch >= '0' && ch <= '9' {
			return uint32(ch), true
		}
	}
	if strings.HasPrefix(token, "F") && len(token) >= 2 && len(token) <= 3 {
		var n int
		if _, err := fmt.Sscanf(token[1:], "%d", &n); err == nil && n >= 1 && n <= 24 {
			return uint32(0x70 + n - 1), true
		}
	}
	named := map[string]uint32{
		"SPACE":    0x20,
		"ENTER":    0x0D,
		"RETURN":   0x0D,
		"TAB":      0x09,
		"ESC":      0x1B,
		"ESCAPE":   0x1B,
		"INSERT":   0x2D,
		"DELETE":   0x2E,
		"HOME":     0x24,
		"END":      0x23,
		"PAGEUP":   0x21,
		"PAGEDOWN": 0x22,
	}
	vk, ok := named[token]
	return vk, ok
}
