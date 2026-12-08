//go:build windows

package tray

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/Mostakim2005/grammar-manager/internal/config"
)

const (
	wmNull        uint32 = 0x0000
	wmDestroy     uint32 = 0x0002
	wmClose       uint32 = 0x0010
	wmLButtonUp   uint32 = 0x0202
	wmRButtonUp   uint32 = 0x0205
	wmTrayIcon    uint32 = 0x0400 + 20
	wmQuitMessage uint32 = 0x0012

	nimAdd    uint32 = 0x00000000
	nimModify uint32 = 0x00000001
	nimDelete uint32 = 0x00000002

	nifMessage uint32 = 0x00000001
	nifIcon    uint32 = 0x00000002
	nifTip     uint32 = 0x00000004
	nifInfo    uint32 = 0x00000010

	niifInfo uint32 = 0x00000001

	mfString    uintptr = 0x00000000
	mfSeparator uintptr = 0x00000800
	mfChecked   uintptr = 0x00000008
	mfPopup     uintptr = 0x00000010

	tpmLeftAlign   uintptr = 0x0000
	tpmBottomAlign uintptr = 0x0020
	tpmRightButton uintptr = 0x0002
	tpmReturnCmd   uintptr = 0x0100

	idiApplication uintptr = 32512

	trayUID uint32 = 1

	cmdToggleEnabled   uintptr = 1001
	cmdToggleDirect    uintptr = 1002
	cmdToggleAutostart uintptr = 1003
	cmdOpenSettings    uintptr = 1004
	cmdQuit            uintptr = 1005
	cmdTogglePopup     uintptr = 1006
	cmdProviderBase    uintptr = 2000
	cmdPresetBase      uintptr = 3000
	cmdPresetMax       uintptr = 4000
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procLoadIconW           = user32.NewProc("LoadIconW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
)

type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

type point struct {
	x int32
	y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type notifyIconDataW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         guid
	hBalloonIcon     uintptr
}

// Tray owns the pure-Go zero-CGO Windows system tray icon and context menu.
type Tray struct {
	mu               sync.Mutex
	hwnd             uintptr
	hIcon            uintptr
	wmTaskbarCreated uint32
	actions          Actions
	running          bool
}

var (
	activeMu   sync.Mutex
	activeTray *Tray
)

// New creates a Windows system tray controller.
func New(actions Actions) *Tray {
	return &Tray{actions: actions}
}

// Run starts the tray window and blocks on its Win32 message loop until Quit is triggered.
func (t *Tray) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	activeMu.Lock()
	activeTray = t
	activeMu.Unlock()
	defer func() {
		activeMu.Lock()
		if activeTray == t {
			activeTray = nil
		}
		activeMu.Unlock()
	}()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, err := syscall.UTF16PtrFromString("GrammarManagerTrayWindow")
	if err != nil {
		return err
	}
	hIcon, _, _ := procLoadIconW.Call(0, idiApplication)

	wc := wndClassExW{
		cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		lpfnWndProc:   syscall.NewCallback(trayWndProc),
		hInstance:     hInst,
		hIcon:         hIcon,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %w", err)
	}

	tbName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	tbMsg, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(tbName)))

	t.mu.Lock()
	t.hwnd = hwnd
	t.hIcon = hIcon
	t.wmTaskbarCreated = uint32(tbMsg)
	t.running = true
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		h := t.hwnd
		t.hwnd = 0
		t.hIcon = 0
		t.running = false
		t.mu.Unlock()
		if h != 0 {
			t.removeIcon(h)
			procDestroyWindow.Call(h)
		}
	}()

	tip := "Grammar Manager"
	if t.actions.GetConfig != nil {
		tip = tooltipForConfig(t.actions.GetConfig())
	}
	if err := addTrayIcon(hwnd, hIcon, tip); err != nil {
		return err
	}

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func tooltipForConfig(cfg config.Config) string {
	if !cfg.Enabled {
		return "Grammar Manager (Paused)"
	}
	return "Grammar Manager — " + cfg.ActivePresetOrFirst().Name
}

func addTrayIcon(hwnd, hIcon uintptr, tip string) error {
	nid := notifyIconDataW{
		cbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:             hwnd,
		uID:              trayUID,
		uFlags:           nifMessage | nifIcon | nifTip,
		uCallbackMessage: wmTrayIcon,
		hIcon:            hIcon,
	}
	copyUTF16(nid.szTip[:], tip)
	if ok, _, err := procShellNotifyIconW.Call(uintptr(nimAdd), uintptr(unsafe.Pointer(&nid))); ok == 0 {
		return fmt.Errorf("Shell_NotifyIconW(NIM_ADD): %w", err)
	}
	return nil
}

// HWND returns the hidden tray window handle (0 if not running).
func (t *Tray) HWND() uintptr {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hwnd
}

// UpdateTooltip refreshes the tray icon hover tooltip to match current config state.
func (t *Tray) UpdateTooltip(cfg config.Config) error {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return nil
	}
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   hwnd,
		uID:    trayUID,
		uFlags: nifTip,
	}
	copyUTF16(nid.szTip[:], tooltipForConfig(cfg))
	if ok, _, err := procShellNotifyIconW.Call(uintptr(nimModify), uintptr(unsafe.Pointer(&nid))); ok == 0 {
		return fmt.Errorf("Shell_NotifyIconW(NIM_MODIFY): %w", err)
	}
	return nil
}

func (t *Tray) readdIcon(hwnd uintptr) {
	t.mu.Lock()
	hIcon := t.hIcon
	t.mu.Unlock()
	tip := "Grammar Manager"
	if t.actions.GetConfig != nil {
		tip = tooltipForConfig(t.actions.GetConfig())
	}
	_ = addTrayIcon(hwnd, hIcon, tip)
}

// ShowBalloon displays a Windows notification balloon attached to the tray icon.
func (t *Tray) ShowBalloon(title, message string) error {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return nil
	}
	nid := notifyIconDataW{
		cbSize:      uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:        hwnd,
		uID:         trayUID,
		uFlags:      nifInfo,
		dwInfoFlags: niifInfo,
	}
	copyUTF16(nid.szInfoTitle[:], title)
	copyUTF16(nid.szInfo[:], message)
	if ok, _, err := procShellNotifyIconW.Call(uintptr(nimModify), uintptr(unsafe.Pointer(&nid))); ok == 0 {
		return fmt.Errorf("Shell_NotifyIconW(NIF_INFO): %w", err)
	}
	return nil
}

// Quit signals the tray message loop to exit cleanly.
func (t *Tray) Quit() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, uintptr(wmClose), 0, 0)
	}
}

func (t *Tray) removeIcon(hwnd uintptr) {
	nid := notifyIconDataW{
		cbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		hWnd:   hwnd,
		uID:    trayUID,
	}
	procShellNotifyIconW.Call(uintptr(nimDelete), uintptr(unsafe.Pointer(&nid)))
}

func trayWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	activeMu.Lock()
	t := activeTray
	activeMu.Unlock()

	switch message {
	case wmTrayIcon:
		ev := uint32(lParam & 0xFFFF)
		if ev == wmRButtonUp || ev == wmLButtonUp {
			if t != nil {
				t.showContextMenu(hwnd)
			}
		}
		return 0
	case wmClose:
		if t != nil {
			t.removeIcon(hwnd)
		}
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if t != nil {
			t.mu.Lock()
			if t.hwnd == hwnd {
				t.hwnd = 0
			}
			t.mu.Unlock()
		}
		procPostQuitMessage.Call(0)
		return 0
	default:
		if t != nil {
			t.mu.Lock()
			tbMsg := t.wmTaskbarCreated
			t.mu.Unlock()
			if tbMsg != 0 && message == tbMsg {
				t.readdIcon(hwnd)
				return 0
			}
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return r
	}
}

func (t *Tray) showContextMenu(hwnd uintptr) {
	if t.actions.GetConfig == nil {
		return
	}
	cfg := t.actions.GetConfig()

	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	enabledLabel := fmt.Sprintf("Active (%s)", cfg.Hotkey)
	enabledFlags := mfString
	if cfg.Enabled {
		enabledFlags |= mfChecked
	}
	appendMenuItem(menu, enabledFlags, cmdToggleEnabled, enabledLabel)

	directFlags := mfString
	if cfg.DirectReplace {
		directFlags |= mfChecked
	}
	appendMenuItem(menu, directFlags, cmdToggleDirect, "Direct Replace (auto-paste)")

	popupFlags := mfString
	if cfg.ShowPresetPopup {
		popupFlags |= mfChecked
	}
	appendMenuItem(menu, popupFlags, cmdTogglePopup, "Show Preset Popup on Hotkey")

	presetMenu, _, _ := procCreatePopupMenu.Call()
	if presetMenu != 0 {
		activePreset := strings.TrimSpace(cfg.ActivePreset)
		limit := len(cfg.Presets)
		if maxItems := int(cmdPresetMax - cmdPresetBase); limit > maxItems {
			limit = maxItems
		}
		for i := 0; i < limit; i++ {
			p := cfg.Presets[i]
			flags := mfString
			if strings.EqualFold(strings.TrimSpace(p.Name), activePreset) {
				flags |= mfChecked
			}
			appendMenuItem(presetMenu, flags, cmdPresetBase+uintptr(i), strings.ReplaceAll(p.Name, "&", "&&"))
		}
		appendMenuItem(menu, mfPopup, presetMenu, "Active Preset")
	}

	providerMenu, _, _ := procCreatePopupMenu.Call()
	if providerMenu != 0 {
		limit := len(cfg.Providers)
		if maxItems := int(cmdPresetBase - cmdProviderBase); limit > maxItems {
			limit = maxItems
		}
		for i := 0; i < limit; i++ {
			p := cfg.Providers[i]
			flags := mfString
			if p.Name == cfg.ActiveProvider {
				flags |= mfChecked
			}
			appendMenuItem(providerMenu, flags, cmdProviderBase+uintptr(i), strings.ReplaceAll(p.Name, "&", "&&"))
		}
		appendMenuItem(menu, mfPopup, providerMenu, "Active Provider")
	}

	autostartFlags := mfString
	if cfg.StartWithWindows {
		autostartFlags |= mfChecked
	}
	appendMenuItem(menu, autostartFlags, cmdToggleAutostart, "Start with Windows")

	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendMenuItem(menu, mfString, cmdOpenSettings, "Open Settings...")
	appendMenuItem(menu, mfString, cmdQuit, "Quit")

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)

	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmLeftAlign|tpmBottomAlign|tpmRightButton|tpmReturnCmd,
		uintptr(pt.x),
		uintptr(pt.y),
		0,
		hwnd,
		0,
	)
	procPostMessageW.Call(hwnd, uintptr(wmNull), 0, 0)

	switch {
	case cmd == cmdToggleEnabled:
		if t.actions.OnToggleEnabled != nil {
			next := !cfg.Enabled
			go t.actions.OnToggleEnabled(next)
		}
	case cmd == cmdToggleDirect:
		if t.actions.OnToggleDirectReplace != nil {
			next := !cfg.DirectReplace
			go t.actions.OnToggleDirectReplace(next)
		}
	case cmd == cmdTogglePopup:
		if t.actions.OnTogglePresetPopup != nil {
			next := !cfg.ShowPresetPopup
			go t.actions.OnTogglePresetPopup(next)
		}
	case cmd == cmdToggleAutostart:
		if t.actions.OnToggleAutostart != nil {
			next := !cfg.StartWithWindows
			go t.actions.OnToggleAutostart(next)
		}
	case cmd == cmdOpenSettings:
		if t.actions.OnOpenSettings != nil {
			go t.actions.OnOpenSettings()
		}
	case cmd == cmdQuit:
		if t.actions.OnQuit != nil {
			t.actions.OnQuit()
		}
		t.removeIcon(hwnd)
		procDestroyWindow.Call(hwnd)
	case cmd >= cmdProviderBase && cmd < cmdPresetBase:
		idx := int(cmd - cmdProviderBase)
		if idx >= 0 && idx < len(cfg.Providers) && t.actions.OnSelectProvider != nil {
			name := cfg.Providers[idx].Name
			go t.actions.OnSelectProvider(name)
		}
	case cmd >= cmdPresetBase && cmd < cmdPresetMax:
		idx := int(cmd - cmdPresetBase)
		if idx >= 0 && idx < len(cfg.Presets) && t.actions.OnSelectPreset != nil {
			name := cfg.Presets[idx].Name
			go t.actions.OnSelectPreset(name)
		}
	}
}

func appendMenuItem(menu, flags, id uintptr, label string) {
	ptr, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	procAppendMenuW.Call(menu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

func copyUTF16(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	encoded := utf16.Encode([]rune(s))
	max := len(dst) - 1
	if len(encoded) > max {
		encoded = encoded[:max]
	}
	copy(dst, encoded)
	dst[len(encoded)] = 0
}
