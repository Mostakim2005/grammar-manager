//go:build windows

package win32

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const (
	popupCmdBase uintptr = 1

	wsPopup uintptr = 0x80000000

	wmNull       uint32 = 0x0000
	wmCancelMode uint32 = 0x001F

	mfString  uintptr = 0x00000000
	mfChecked uintptr = 0x00000008

	tpmLeftAlign uintptr = 0x0000
	tpmTopAlign  uintptr = 0x0000
	tpmNoNotify  uintptr = 0x0080
	tpmReturnCmd uintptr = 0x0100
)

var (
	procGetGUIThreadInfo   = user32.NewProc("GetGUIThreadInfo")
	procClientToScreen     = user32.NewProc("ClientToScreen")
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	procAppendMenuW        = user32.NewProc("AppendMenuW")
	procSetMenuDefaultItem = user32.NewProc("SetMenuDefaultItem")
	procTrackPopupMenuEx   = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu        = user32.NewProc("DestroyMenu")
	procPostMessageW       = user32.NewProc("PostMessageW")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
)

type winRect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type guiThreadInfo struct {
	cbSize        uint32
	flags         uint32
	hwndActive    uintptr
	hwndFocus     uintptr
	hwndCapture   uintptr
	hwndMenuOwner uintptr
	hwndMoveSize  uintptr
	hwndCaret     uintptr
	rcCaret       winRect
}

type popupWndClassExW struct {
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

var (
	popupClassOnce sync.Once
	popupClassErr  error
	popupClassName *uint16
	popupHInst     uintptr
	popupWndProc   uintptr
)

func ensurePopupWindowClass() error {
	popupClassOnce.Do(func() {
		popupHInst, _, _ = procGetModuleHandleW.Call(0)
		className, err := syscall.UTF16PtrFromString("GrammarManagerPresetPopupWindow")
		if err != nil {
			popupClassErr = err
			return
		}
		popupClassName = className
		popupWndProc = syscall.NewCallback(func(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
			r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
			return r
		})
		wc := popupWndClassExW{
			cbSize:        uint32(unsafe.Sizeof(popupWndClassExW{})),
			lpfnWndProc:   popupWndProc,
			hInstance:     popupHInst,
			lpszClassName: popupClassName,
		}
		atom, _, regErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			popupClassErr = fmt.Errorf("RegisterClassExW(popup): %w", regErr)
		}
	})
	return popupClassErr
}

// SelectPresetPopup displays a native Win32 popup menu anchored at the active caret or cursor.
func (w *WindowsBridge) SelectPresetPopup(ctx context.Context, presetNames []string, activePreset string) (string, bool, error) {
	if len(presetNames) == 0 {
		return "", false, nil
	}
	if err := ensurePopupWindowClass(); err != nil {
		return "", false, err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pt := resolvePopupAnchor()

	popupHWND, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(popupClassName)),
		uintptr(unsafe.Pointer(popupClassName)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, popupHInst, 0,
	)
	if popupHWND == 0 {
		return "", false, fmt.Errorf("CreateWindowExW(popup): %w", err)
	}
	defer procDestroyWindow.Call(popupHWND)

	hMenu, _, err := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return "", false, fmt.Errorf("CreatePopupMenu: %w", err)
	}
	defer procDestroyMenu.Call(hMenu)

	defaultCmd := popupCmdBase
	activeNorm := strings.TrimSpace(activePreset)
	for i, name := range presetNames {
		escaped := strings.ReplaceAll(name, "&", "&&")
		label := escaped
		if i < 9 {
			label = fmt.Sprintf("&%d  %s", i+1, escaped)
		}
		flags := mfString
		cmdID := popupCmdBase + uintptr(i)
		if strings.EqualFold(strings.TrimSpace(name), activeNorm) {
			flags |= mfChecked
			defaultCmd = cmdID
		}
		ptr, ptrErr := syscall.UTF16PtrFromString(label)
		if ptrErr != nil {
			continue
		}
		_, _, _ = procAppendMenuW.Call(hMenu, flags, cmdID, uintptr(unsafe.Pointer(ptr)))
	}
	_, _, _ = procSetMenuDefaultItem.Call(hMenu, defaultCmd, 0)

	menuDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_, _, _ = procPostMessageW.Call(popupHWND, uintptr(wmCancelMode), 0, 0)
		case <-menuDone:
		}
	}()

	_, _, _ = procSetForegroundWindow.Call(popupHWND)
	cmd, _, _ := procTrackPopupMenuEx.Call(
		hMenu,
		tpmLeftAlign|tpmTopAlign|tpmReturnCmd|tpmNoNotify,
		uintptr(pt.x),
		uintptr(pt.y),
		popupHWND,
		0,
	)
	close(menuDone)
	_, _, _ = procPostMessageW.Call(popupHWND, uintptr(wmNull), 0, 0)

	if cmd == 0 {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		return "", false, nil
	}
	idx := int(cmd - popupCmdBase)
	if idx < 0 || idx >= len(presetNames) {
		return "", false, nil
	}
	return presetNames[idx], true, nil
}

func resolvePopupAnchor() winPoint {
	var info guiThreadInfo
	info.cbSize = uint32(unsafe.Sizeof(info))
	if ok, _, _ := procGetGUIThreadInfo.Call(0, uintptr(unsafe.Pointer(&info))); ok != 0 && info.hwndCaret != 0 {
		pt := winPoint{x: info.rcCaret.left, y: info.rcCaret.bottom}
		if mapped, _, _ := procClientToScreen.Call(info.hwndCaret, uintptr(unsafe.Pointer(&pt))); mapped != 0 {
			if pt.x != 0 || pt.y != 0 {
				return pt
			}
		}
	}
	var cursor winPoint
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	return cursor
}
