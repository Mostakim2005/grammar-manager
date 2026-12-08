//go:build !windows

package win32

import "context"

// SelectPresetPopup is a non-Windows stub implementing OSBridge.
func (w *WindowsBridge) SelectPresetPopup(ctx context.Context, presetNames []string, activePreset string) (string, bool, error) {
	return "", false, errWindowsOnly
}
