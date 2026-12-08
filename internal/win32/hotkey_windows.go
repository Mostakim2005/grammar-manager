//go:build windows

package win32

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"
)

const (
	hotkeyID       uintptr = 1
	pmNoRemove     uintptr = 0
	wmQuit         uint32  = 0x0012
	wmHotkey       uint32  = 0x0312
	wmUpdateHotkey uint32  = 0x0400 + 10
)

var (
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPeekMessageW       = user32.NewProc("PeekMessageW")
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

type hotkeyUpdateReq struct {
	spec HotkeySpec
	res  chan error
}

// HotkeyManager owns a dedicated OS-locked thread running GetMessageW for global hotkeys.
type HotkeyManager struct {
	mu         sync.Mutex
	updateMu   sync.Mutex
	threadID   uint32
	activeSpec HotkeySpec
	hasActive  bool
	reqCh      chan hotkeyUpdateReq
	done       chan struct{}
	started    bool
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
	m.reqCh = make(chan hotkeyUpdateReq, 1)
	m.mu.Unlock()

	ready := make(chan error, 1)
	go m.loop(spec, onTrigger, ready)
	return <-ready
}

func (m *HotkeyManager) loop(initial HotkeySpec, onTrigger func(), ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		m.mu.Lock()
		active := m.hasActive
		m.hasActive = false
		m.threadID = 0
		m.started = false
		done := m.done
		m.mu.Unlock()
		if active {
			procUnregisterHotKey.Call(0, hotkeyID)
		}
		if done != nil {
			close(done)
		}
	}()

	tid, _, _ := procGetCurrentThreadID.Call()
	var initMsg winMsg
	_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&initMsg)), 0, 0, 0, pmNoRemove)

	m.mu.Lock()
	m.threadID = uint32(tid)
	reqCh := m.reqCh
	m.mu.Unlock()

	initErr := registerKey(initial)
	if initErr == nil {
		m.mu.Lock()
		m.activeSpec = initial
		m.hasActive = true
		m.mu.Unlock()
	}
	ready <- initErr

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
			var req hotkeyUpdateReq
			select {
			case req = <-reqCh:
			default:
				continue
			}

			m.mu.Lock()
			prev := m.activeSpec
			wasActive := m.hasActive
			m.mu.Unlock()

			if wasActive {
				procUnregisterHotKey.Call(0, hotkeyID)
			}
			err := registerKey(req.spec)
			if err == nil {
				m.mu.Lock()
				m.activeSpec = req.spec
				m.hasActive = true
				m.mu.Unlock()
			} else if wasActive {
				rbErr := registerKey(prev)
				m.mu.Lock()
				if rbErr == nil {
					m.activeSpec = prev
					m.hasActive = true
				} else {
					m.hasActive = false
				}
				m.mu.Unlock()
			} else {
				m.mu.Lock()
				m.hasActive = false
				m.mu.Unlock()
			}

			if req.res != nil {
				req.res <- err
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
	m.updateMu.Lock()
	defer m.updateMu.Unlock()

	m.mu.Lock()
	if !m.started || m.threadID == 0 || m.reqCh == nil {
		m.mu.Unlock()
		return fmt.Errorf("hotkey manager is not running")
	}
	tid := m.threadID
	done := m.done
	reqCh := m.reqCh
	m.mu.Unlock()

	select {
	case <-reqCh:
	default:
	}

	req := hotkeyUpdateReq{
		spec: spec,
		res:  make(chan error, 1),
	}
	select {
	case reqCh <- req:
	case <-done:
		return errors.New("hotkey manager stopped")
	}

	ok, _, err := procPostThreadMessageW.Call(uintptr(tid), uintptr(wmUpdateHotkey), 0, 0)
	if ok == 0 {
		select {
		case <-reqCh:
		default:
		}
		return fmt.Errorf("PostThreadMessageW(update): %w", err)
	}
	select {
	case resErr := <-req.res:
		return resErr
	case <-done:
		return errors.New("hotkey manager stopped")
	}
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
