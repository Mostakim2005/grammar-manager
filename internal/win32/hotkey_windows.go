//go:build windows

package win32

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"
)

const (
	hotkeyID       uintptr = 1
	wmQuit         uint32  = 0x0012
	wmHotkey       uint32  = 0x0312
	wmUpdateHotkey uint32  = 0x0400 + 10
)

var (
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
)

type winPoint struct {
	x int32
	y int32
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      winPoint
}

// HotkeyManager owns a dedicated OS-locked thread running GetMessageW for global hotkeys.
type HotkeyManager struct {
	mu          sync.Mutex
	threadID    uint32
	pendingSpec HotkeySpec
	updateRes   chan error
	done        chan struct{}
	started     bool
}

// NewHotkeyManager constructs a Windows global hotkey manager.
func NewHotkeyManager() *HotkeyManager {
	return &HotkeyManager{}
}

// Start registers the initial global hotkey and begins listening until Stop is called.
func (m *HotkeyManager) Start(hotkey string, onTrigger func()) error {
	spec, err := ParseHotkey(hotkey)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return m.UpdateHotkey(hotkey)
	}
	m.started = true
	m.done = make(chan struct{})
	m.mu.Unlock()

	ready := make(chan error, 1)
	go m.loop(spec, onTrigger, ready)
	return <-ready
}

func (m *HotkeyManager) loop(initial HotkeySpec, onTrigger func(), ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.done)

	tid, _, _ := procGetCurrentThreadID.Call()
	m.mu.Lock()
	m.threadID = uint32(tid)
	m.mu.Unlock()

	if err := registerKey(initial); err != nil {
		m.mu.Lock()
		m.started = false
		m.mu.Unlock()
		ready <- err
		return
	}
	ready <- nil
	defer procUnregisterHotKey.Call(0, hotkeyID)

	var msg winMsg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		switch msg.message {
		case wmHotkey:
			if onTrigger != nil {
				go onTrigger()
			}
		case wmUpdateHotkey:
			m.mu.Lock()
			next := m.pendingSpec
			resCh := m.updateRes
			m.mu.Unlock()

			procUnregisterHotKey.Call(0, hotkeyID)
			err := registerKey(next)
			if resCh != nil {
				resCh <- err
			}
		}
	}
}

func registerKey(spec HotkeySpec) error {
	ok, _, err := procRegisterHotKey.Call(
		0,
		hotkeyID,
		uintptr(spec.Modifiers|ModNoRepeat),
		uintptr(spec.Key),
	)
	if ok == 0 {
		return fmt.Errorf("RegisterHotKey failed: %w", err)
	}
	return nil
}

// UpdateHotkey live-rebinds the active global hotkey on the message-loop thread.
func (m *HotkeyManager) UpdateHotkey(hotkey string) error {
	spec, err := ParseHotkey(hotkey)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if !m.started || m.threadID == 0 {
		m.mu.Unlock()
		return fmt.Errorf("hotkey manager is not running")
	}
	resCh := make(chan error, 1)
	m.pendingSpec = spec
	m.updateRes = resCh
	tid := m.threadID
	m.mu.Unlock()

	ok, _, err := procPostThreadMessageW.Call(uintptr(tid), uintptr(wmUpdateHotkey), 0, 0)
	if ok == 0 {
		return fmt.Errorf("PostThreadMessageW(update): %w", err)
	}
	return <-resCh
}

// Stop terminates the hotkey message loop and unregisters the active hotkey.
func (m *HotkeyManager) Stop() error {
	m.mu.Lock()
	if !m.started {
		m.mu.Unlock()
		return nil
	}
	tid := m.threadID
	done := m.done
	m.started = false
	m.mu.Unlock()

	_, _, _ = procPostThreadMessageW.Call(uintptr(tid), uintptr(wmQuit), 0, 0)
	<-done
	return nil
}
