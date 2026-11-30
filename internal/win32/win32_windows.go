//go:build windows

package win32

import (
	"context"
	"errors"
)

// WindowsBridge implements OSBridge using zero-CGO Win32 syscalls (golang.org/x/sys/windows).
// Phase 1 implementation targets:
//   - RegisterHotKey + GetMessage loop
//   - GetAsyncKeyState polling for Ctrl/Alt/Shift release
//   - GetForegroundWindow + QueryFullProcessImageNameW for app blocklist
//   - GetClipboardSequenceNumber polling + CF_UNICODETEXT snapshot/restore
//   - SendInput for Ctrl+C / Ctrl+V
type WindowsBridge struct{}

func (w *WindowsBridge) WaitModifiersReleased(ctx context.Context) error {
	return errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) ForegroundProcessName() (string, error) {
	return "", errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) SnapshotClipboardText() (string, bool, error) {
	return "", false, errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) RestoreClipboardText(text string, hadText bool) error {
	return errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) CopySelection(ctx context.Context) (string, error) {
	return "", errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) WriteClipboardText(text string) error {
	return errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) PasteClipboard() error {
	return errors.New("not implemented: Phase 1")
}
func (w *WindowsBridge) ShowToast(title, message string) error {
	return errors.New("not implemented: Phase 1")
}