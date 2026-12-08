//go:build !windows

package win32

import (
	"context"
	"errors"
)

var errWindowsOnly = errors.New("win32 OSBridge is only supported on Windows")

// WindowsBridge is a non-Windows stub so cross-platform unit tests compile cleanly.
type WindowsBridge struct {
	Notifier  func(title, message string) error
	OwnerHWND func() uintptr
}

func NewWindowsBridge() *WindowsBridge                                   { return &WindowsBridge{} }
func (w *WindowsBridge) WaitModifiersReleased(ctx context.Context) error { return errWindowsOnly }
func (w *WindowsBridge) ForegroundProcessName() (string, error)          { return "", errWindowsOnly }
func (w *WindowsBridge) ForegroundWindow() uintptr                       { return 0 }
func (w *WindowsBridge) FocusWindow(context.Context, uintptr) bool       { return false }
func (w *WindowsBridge) SnapshotClipboardText() (string, bool, error) {
	return "", false, errWindowsOnly
}
func (w *WindowsBridge) RestoreClipboardText(string, bool) error { return errWindowsOnly }
func (w *WindowsBridge) CopySelection(ctx context.Context) (string, bool, error) {
	return "", false, errWindowsOnly
}
func (w *WindowsBridge) WriteClipboardText(string) error { return errWindowsOnly }
func (w *WindowsBridge) PasteClipboard() error           { return errWindowsOnly }
func (w *WindowsBridge) ShowToast(string, string) error  { return nil }

// HotkeyManager is a non-Windows stub implementing HotkeyListener.
type HotkeyManager struct{}

func NewHotkeyManager() *HotkeyManager              { return &HotkeyManager{} }
func (m *HotkeyManager) Start(string, func()) error { return errWindowsOnly }
func (m *HotkeyManager) UpdateHotkey(string) error  { return errWindowsOnly }
func (m *HotkeyManager) Stop() error                { return nil }
func OpenBrowser(url string) error                  { return errWindowsOnly }
