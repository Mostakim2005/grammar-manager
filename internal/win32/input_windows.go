//go:build windows

package win32

import (
	"context"
	"fmt"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	vkControl uint16 = 0x11
	vkMenu    uint16 = 0x12 // Alt
	vkShift   uint16 = 0x10
	vkLWin    uint16 = 0x5B
	vkRWin    uint16 = 0x5C
	vkC       uint16 = 0x43
	vkV       uint16 = 0x56

	inputKeyboard    uint32 = 1
	keyeventfKeyUp   uint32 = 0x0002
	modifierPollTick        = 10 * time.Millisecond
	modifierPollMax         = 500 * time.Millisecond

	processQueryLimitedInformation uint32 = 0x1000
)

var (
	procGetAsyncKeyState         = user32.NewProc("GetAsyncKeyState")
	procSendInput                = user32.NewProc("SendInput")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procQueryFullProcessImageW   = kernel32.NewProc("QueryFullProcessImageNameW")
)

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// inputEvent matches Win32 INPUT on both 32-bit (28 bytes) and 64-bit (40 bytes) Windows.
type inputEvent struct {
	inputType uint32
	ki        keybdInput
	padding   [8]byte
}

// WaitModifiersReleased polls GetAsyncKeyState until modifier keys are released (capped at ~500ms).
func (w *WindowsBridge) WaitModifiersReleased(ctx context.Context) error {
	deadline := time.Now().Add(modifierPollMax)
	for {
		if !anyModifierDown() {
			return nil
		}
		if time.Now().After(deadline) {
			return ErrModifiersHeld
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(modifierPollTick):
		}
	}
}

func anyModifierDown() bool {
	for _, vk := range []uint16{vkControl, vkMenu, vkShift, vkLWin, vkRWin} {
		state, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
		if (uint16(state) & 0x8000) != 0 {
			return true
		}
	}
	return false
}

func sendCtrlCombo(vk uint16) error {
	events := [4]inputEvent{
		{inputType: inputKeyboard, ki: keybdInput{wVk: vkControl}},
		{inputType: inputKeyboard, ki: keybdInput{wVk: vk}},
		{inputType: inputKeyboard, ki: keybdInput{wVk: vk, dwFlags: keyeventfKeyUp}},
		{inputType: inputKeyboard, ki: keybdInput{wVk: vkControl, dwFlags: keyeventfKeyUp}},
	}
	sent, _, err := procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		unsafe.Sizeof(events[0]),
	)
	if sent != uintptr(len(events)) {
		return fmt.Errorf("SendInput sent %d/%d events: %w", sent, len(events), err)
	}
	return nil
}

// ForegroundWindow returns the active foreground HWND.
func (w *WindowsBridge) ForegroundWindow() uintptr {
	hwnd, _, _ := procGetForegroundWindow.Call()
	return hwnd
}

// FocusWindow attempts to restore focus to hwnd and polls until active or timed out.
func (w *WindowsBridge) FocusWindow(ctx context.Context, hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	if w.ForegroundWindow() == hwnd {
		return true
	}
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	deadline := time.Now().Add(150 * time.Millisecond)
	for {
		if w.ForegroundWindow() == hwnd {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// ForegroundProcessName resolves the active foreground window's executable basename (e.g., WindowsTerminal.exe).
func (w *WindowsBridge) ForegroundProcessName() (string, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return "", nil
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return "", nil
	}
	handle, _, err := procOpenProcess.Call(uintptr(processQueryLimitedInformation), 0, uintptr(pid))
	if handle == 0 {
		return "", fmt.Errorf("OpenProcess(%d): %w", pid, err)
	}
	defer procCloseHandle.Call(handle)

	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	ok, _, err := procQueryFullProcessImageW.Call(
		handle,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if ok == 0 {
		return "", fmt.Errorf("QueryFullProcessImageNameW: %w", err)
	}
	return filepath.Base(syscall.UTF16ToString(buf[:size])), nil
}
