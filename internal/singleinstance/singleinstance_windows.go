//go:build windows

package singleinstance

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	mutexName        = `Local\GrammarManager.SingleInstance`
	errAlreadyExists = 183
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW = kernel32.NewProc("CreateMutexW")
	procCloseHandle  = kernel32.NewProc("CloseHandle")
)

// Guard holds the single-instance mutex for the lifetime of the process.
type Guard struct {
	handle uintptr
}

// Acquire creates the named mutex. The second return value is false when another
// Grammar Manager instance already owns it.
func Acquire() (*Guard, bool, error) {
	namePtr, err := syscall.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, false, err
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(namePtr)))
	if h == 0 {
		return nil, false, fmt.Errorf("CreateMutexW: %w", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errAlreadyExists {
		procCloseHandle.Call(h)
		return nil, false, nil
	}
	return &Guard{handle: h}, true, nil
}

// Release closes the mutex handle.
func (g *Guard) Release() error {
	if g == nil || g.handle == 0 {
		return nil
	}
	procCloseHandle.Call(g.handle)
	g.handle = 0
	return nil
}
