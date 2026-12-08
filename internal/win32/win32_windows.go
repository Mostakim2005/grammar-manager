//go:build windows

package win32

import "syscall"

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

// WindowsBridge implements OSBridge using zero-CGO Win32 syscalls from the Go standard library.
type WindowsBridge struct {
	// Notifier optionally routes toast messages through the active system tray icon.
	Notifier func(title, message string) error
	// OwnerHWND optionally returns the hidden tray HWND for OpenClipboard ownership.
	OwnerHWND func() uintptr
}

// NewWindowsBridge constructs a ready-to-use WindowsBridge.
func NewWindowsBridge() *WindowsBridge {
	return &WindowsBridge{}
}
