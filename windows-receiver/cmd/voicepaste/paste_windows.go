//go:build windows

package main

import (
	"errors"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                     = syscall.NewLazyDLL("user32.dll")
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard          = user32.NewProc("OpenClipboard")
	procCloseClipboard         = user32.NewProc("CloseClipboard")
	procEmptyClipboard         = user32.NewProc("EmptyClipboard")
	procSetClipboardData       = user32.NewProc("SetClipboardData")
	procGetClipboardData       = user32.NewProc("GetClipboardData")
	procIsClipboardFormatAvail = user32.NewProc("IsClipboardFormatAvailable")
	procKeybdEvent             = user32.NewProc("keybd_event")
	procGlobalAlloc            = kernel32.NewProc("GlobalAlloc")
	procGlobalLock             = kernel32.NewProc("GlobalLock")
	procGlobalUnlock           = kernel32.NewProc("GlobalUnlock")
	procLstrlenW               = kernel32.NewProc("lstrlenW")
	procMoveMemory             = kernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText  = 13
	gmemMoveable   = 0x0002
	vkControl      = 0x11
	vkV            = 0x56
	keyeventKeyUp  = 0x0002
	clipboardTries = 20
)

func writeClipboardText(text string) error {
	if err := openClipboardWithRetry(); err != nil {
		return err
	}
	defer procCloseClipboard.Call()

	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		return err
	}

	utf16Text, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	size := uintptr(len(utf16Text) * 2)
	hMem, _, err := procGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return err
	}
	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return err
	}
	procMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16Text[0])), size)
	procGlobalUnlock.Call(hMem)

	if r, _, err := procSetClipboardData.Call(cfUnicodeText, hMem); r == 0 {
		return err
	}
	return nil
}

func readClipboardText() (string, bool, error) {
	available, _, _ := procIsClipboardFormatAvail.Call(cfUnicodeText)
	if available == 0 {
		return "", false, nil
	}
	if err := openClipboardWithRetry(); err != nil {
		return "", false, err
	}
	defer procCloseClipboard.Call()

	hMem, _, err := procGetClipboardData.Call(cfUnicodeText)
	if hMem == 0 {
		return "", false, err
	}
	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return "", false, err
	}
	defer procGlobalUnlock.Call(hMem)

	length, _, _ := procLstrlenW.Call(ptr)
	raw := make([]uint16, int(length))
	if len(raw) > 0 {
		procMoveMemory.Call(uintptr(unsafe.Pointer(&raw[0])), ptr, uintptr(len(raw)*2))
	}
	return syscall.UTF16ToString(raw), true, nil
}

func sendPasteShortcut() error {
	if r, _, err := procKeybdEvent.Call(vkControl, 0, 0, 0); r == 0 && err != syscall.Errno(0) {
		return err
	}
	time.Sleep(20 * time.Millisecond)
	procKeybdEvent.Call(vkV, 0, 0, 0)
	time.Sleep(20 * time.Millisecond)
	procKeybdEvent.Call(vkV, 0, keyeventKeyUp, 0)
	time.Sleep(20 * time.Millisecond)
	procKeybdEvent.Call(vkControl, 0, keyeventKeyUp, 0)
	return nil
}

func openClipboardWithRetry() error {
	var lastErr error
	for i := 0; i < clipboardTries; i++ {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		lastErr = err
		time.Sleep(25 * time.Millisecond)
	}
	if lastErr == nil || lastErr == syscall.Errno(0) {
		return errors.New("failed to open clipboard")
	}
	return lastErr
}
