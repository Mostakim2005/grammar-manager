//go:build windows

package win32

import (
	"fmt"
	"net/url"
	"strings"
	"syscall"
	"unsafe"
)

const swShowNormal uintptr = 1

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

// ShowToast delegates to the active tray icon balloon notifier when wired.
func (w *WindowsBridge) ShowToast(title, message string) error {
	if w.Notifier != nil {
		return w.Notifier(title, message)
	}
	return nil
}

// OpenBrowser opens a validated loopback HTTP URL in the default Windows browser via ShellExecuteW.
func OpenBrowser(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid browser URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "http") {
		return fmt.Errorf("refusing non-http URL scheme %q", u.Scheme)
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" {
		return fmt.Errorf("refusing non-loopback browser host %q", u.Hostname())
	}

	verbPtr, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	urlPtr, err := syscall.UTF16PtrFromString(u.String())
	if err != nil {
		return err
	}
	r, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verbPtr)),
		uintptr(unsafe.Pointer(urlPtr)),
		0,
		0,
		swShowNormal,
	)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW failed (code %d): %w", r, callErr)
	}
	return nil
}
