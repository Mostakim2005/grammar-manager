//go:build !windows

package singleinstance

// Guard is a no-op outside Windows.
type Guard struct{}

// Acquire always reports the first instance outside Windows.
func Acquire() (*Guard, bool, error) { return &Guard{}, true, nil }

// Release is a no-op outside Windows.
func (g *Guard) Release() error { return nil }
