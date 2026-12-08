//go:build windows

package win32

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	cfUnicodeText uint32  = 13
	gmemMoveable  uintptr = 0x0002

	clipboardOpenRetries = 10
	clipboardOpenDelay   = 10 * time.Millisecond
	clipboardPollTick    = 15 * time.Millisecond
	clipboardPollMax     = 500 * time.Millisecond
	maxClipboardRunes    = 4 * 1024 * 1024
)

var (
	procOpenClipboard              = user32.NewProc("OpenClipboard")
	procCloseClipboard             = user32.NewProc("CloseClipboard")
	procEmptyClipboard             = user32.NewProc("EmptyClipboard")
	procGetClipboardData           = user32.NewProc("GetClipboardData")
	procSetClipboardData           = user32.NewProc("SetClipboardData")
	procGetClipboardSequenceNumber = user32.NewProc("GetClipboardSequenceNumber")

	procGlobalAlloc  = kernel32.NewProc("GlobalAlloc")
	procGlobalLock   = kernel32.NewProc("GlobalLock")
	procGlobalUnlock = kernel32.NewProc("GlobalUnlock")
	procGlobalFree   = kernel32.NewProc("GlobalFree")
	procGlobalSize   = kernel32.NewProc("GlobalSize")
	procRtlMoveMem   = kernel32.NewProc("RtlMoveMemory")
)

func (w *WindowsBridge) clipboardOwner() uintptr {
	if w != nil && w.OwnerHWND != nil {
		return w.OwnerHWND()
	}
	return 0
}

func openClipboardWithRetry(owner uintptr) error {
	var lastErr error
	for i := 0; i < clipboardOpenRetries; i++ {
		ok, _, err := procOpenClipboard.Call(owner)
		if ok != 0 {
			return nil
		}
		lastErr = err
		time.Sleep(clipboardOpenDelay)
	}
	return fmt.Errorf("OpenClipboard failed after retries: %w", lastErr)
}

func getClipboardSequenceNumber() uint32 {
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return uint32(r)
}

func readUnicodeTextLocked() (string, bool, error) {
	hMem, _, _ := procGetClipboardData.Call(uintptr(cfUnicodeText))
	if hMem == 0 {
		return "", false, nil
	}
	size, _, _ := procGlobalSize.Call(hMem)
	if size < 2 {
		return "", true, nil
	}
	runes := size / 2
	if runes > maxClipboardRunes {
		runes = maxClipboardRunes
	}
	byteLen := runes * 2

	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return "", false, fmt.Errorf("GlobalLock: %w", err)
	}
	defer procGlobalUnlock.Call(hMem)

	buf := make([]uint16, runes)
	procRtlMoveMem.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, byteLen)
	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(buf[:n]), true, nil
}

// SnapshotClipboardText reads CF_UNICODETEXT from the Windows clipboard without altering it.
func (w *WindowsBridge) SnapshotClipboardText() (string, bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := openClipboardWithRetry(w.clipboardOwner()); err != nil {
		return "", false, err
	}
	defer procCloseClipboard.Call()
	return readUnicodeTextLocked()
}

// WriteClipboardText replaces the Windows clipboard with UTF-16 text.
func (w *WindowsBridge) WriteClipboardText(text string) error {
	clean := strings.ReplaceAll(text, "\x00", "")
	u16, err := syscall.UTF16FromString(clean)
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := openClipboardWithRetry(w.clipboardOwner()); err != nil {
		return err
	}
	defer procCloseClipboard.Call()

	if ok, _, err := procEmptyClipboard.Call(); ok == 0 {
		return fmt.Errorf("EmptyClipboard: %w", err)
	}
	byteLen := uintptr(len(u16) * 2)
	hMem, _, err := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc: %w", err)
	}
	dst, _, err := procGlobalLock.Call(hMem)
	if dst == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock: %w", err)
	}
	procRtlMoveMem.Call(dst, uintptr(unsafe.Pointer(&u16[0])), byteLen)
	procGlobalUnlock.Call(hMem)

	if r, _, err := procSetClipboardData.Call(uintptr(cfUnicodeText), hMem); r == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData: %w", err)
	}
	return nil
}

// RestoreClipboardText restores the previously snapshotted clipboard text or clears it if empty.
func (w *WindowsBridge) RestoreClipboardText(text string, hadText bool) error {
	if !hadText {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		if err := openClipboardWithRetry(w.clipboardOwner()); err != nil {
			return err
		}
		defer procCloseClipboard.Call()
		_, _, _ = procEmptyClipboard.Call()
		return nil
	}
	return w.WriteClipboardText(text)
}

// CopySelection injects Ctrl+C and polls GetClipboardSequenceNumber until the target app updates the clipboard.
func (w *WindowsBridge) CopySelection(ctx context.Context) (string, bool, error) {
	seqBefore := getClipboardSequenceNumber()
	if err := sendCtrlCombo(vkC); err != nil {
		return "", false, err
	}
	deadline := time.Now().Add(clipboardPollMax)
	changed := false
	for {
		if getClipboardSequenceNumber() != seqBefore {
			changed = true
			break
		}
		if time.Now().After(deadline) {
			break
		}
		select {
		case <-ctx.Done():
			return "", false, ctx.Err()
		case <-time.After(clipboardPollTick):
		}
	}
	if !changed {
		return "", false, nil
	}
	text, _, err := w.SnapshotClipboardText()
	return text, true, err
}

// PasteClipboard injects Ctrl+V into the active foreground application.
func (w *WindowsBridge) PasteClipboard() error {
	return sendCtrlCombo(vkV)
}
