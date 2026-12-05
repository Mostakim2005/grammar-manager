//go:build windows

package win32

import "os/exec"

// ShowToast delegates to the active tray icon balloon notifier when wired.
func (w *WindowsBridge) ShowToast(title, message string) error {
	if w.Notifier != nil {
		return w.Notifier(title, message)
	}
	return nil
}

// OpenBrowser opens url in the default Windows browser without flashing a console window.
func OpenBrowser(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
