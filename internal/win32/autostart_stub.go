//go:build !windows

package win32

// SetAutostart is a no-op outside Windows.
func SetAutostart(enable bool) error { return nil }

// IsAutostartEnabled always returns false outside Windows.
func IsAutostartEnabled() (bool, error) { return false, nil }
