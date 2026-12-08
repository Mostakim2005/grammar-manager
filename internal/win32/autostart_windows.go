//go:build windows

package win32

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser uintptr = 0x80000001
	keyQueryValue   uintptr = 0x0001
	keySetValue     uintptr = 0x0002
	regSZ           uintptr = 1
	errFileNotFound uintptr = 2

	autostartKeyPath   = `Software\Microsoft\Windows\CurrentVersion\Run`
	autostartValueName = "GrammarManager"
)

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")
	procRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")
)

// SetAutostart writes or removes HKCU\Software\Microsoft\Windows\CurrentVersion\Run\GrammarManager.
func SetAutostart(enable bool) error {
	subKey, err := syscall.UTF16PtrFromString(autostartKeyPath)
	if err != nil {
		return err
	}
	valName, err := syscall.UTF16PtrFromString(autostartValueName)
	if err != nil {
		return err
	}

	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0,
		keySetValue,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r != 0 {
		return fmt.Errorf("RegOpenKeyExW failed with code %d", r)
	}
	defer procRegCloseKey.Call(hKey)

	if !enable {
		r, _, _ = procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(valName)))
		if r != 0 && r != errFileNotFound {
			return fmt.Errorf("RegDeleteValueW failed with code %d", r)
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	u16, err := syscall.UTF16FromString(`"` + exePath + `"`)
	if err != nil {
		return err
	}
	byteLen := uintptr(len(u16) * 2)
	r, _, _ = procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&u16[0])),
		byteLen,
	)
	if r != 0 {
		return fmt.Errorf("RegSetValueExW failed with code %d", r)
	}
	return nil
}

// IsAutostartEnabled checks whether GrammarManager is registered in HKCU Run.
func IsAutostartEnabled() (bool, error) {
	subKey, err := syscall.UTF16PtrFromString(autostartKeyPath)
	if err != nil {
		return false, err
	}
	valName, err := syscall.UTF16PtrFromString(autostartValueName)
	if err != nil {
		return false, err
	}

	var hKey uintptr
	r, _, _ := procRegOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKey)),
		0,
		keyQueryValue,
		uintptr(unsafe.Pointer(&hKey)),
	)
	if r != 0 {
		return false, nil
	}
	defer procRegCloseKey.Call(hKey)

	var typ uint32
	var dataLen uint32
	r, _, _ = procRegQueryValueEx.Call(
		hKey,
		uintptr(unsafe.Pointer(valName)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		0,
		uintptr(unsafe.Pointer(&dataLen)),
	)
	if r == errFileNotFound {
		return false, nil
	}
	if r != 0 {
		return false, fmt.Errorf("RegQueryValueExW failed with code %d", r)
	}
	return dataLen > 2, nil
}
