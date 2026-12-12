package main

import (
	"errors"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmSetIcon        = 0x0080
	iconSmall        = 0
	iconBig          = 1
	imageIcon        = 1
	lrLoadFromFile   = 0x0010
	lrDefaultSize    = 0x0040
	gmemMoveable     = 0x0002
	cfUnicodeText    = 13
	windowIconFile   = "提示词工程图标.ico"
	embeddedIconResID = 1
)

var (
	procLoadImageW       = user32DLL.NewProc("LoadImageW")
	procSendMessageW     = user32DLL.NewProc("SendMessageW")
	procOpenClipboard    = user32DLL.NewProc("OpenClipboard")
	procCloseClipboard   = user32DLL.NewProc("CloseClipboard")
	procEmptyClipboard   = user32DLL.NewProc("EmptyClipboard")
	procSetClipboardData = user32DLL.NewProc("SetClipboardData")
	procGlobalAlloc      = kernel32DLL.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32DLL.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32DLL.NewProc("GlobalUnlock")
	procGlobalFree       = kernel32DLL.NewProc("GlobalFree")
	procGetModuleHandleW = kernel32DLL.NewProc("GetModuleHandleW")
)

func setWindowIcon(hwnd uintptr, dataDir string) {
	if hwnd == 0 {
		return
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	smallIcon, _, _ := procLoadImageW.Call(hInst, embeddedIconResID, imageIcon, 16, 16, 0)
	bigIcon, _, _ := procLoadImageW.Call(hInst, embeddedIconResID, imageIcon, 32, 32, 0)

	if smallIcon == 0 || bigIcon == 0 {
		icoPath := filepath.Join(dataDir, windowIconFile)
		if icoPtr, err := windows.UTF16PtrFromString(icoPath); err == nil {
			if smallIcon == 0 {
				smallIcon, _, _ = procLoadImageW.Call(0, uintptr(unsafe.Pointer(icoPtr)), imageIcon, 16, 16, lrLoadFromFile)
			}
			if bigIcon == 0 {
				bigIcon, _, _ = procLoadImageW.Call(0, uintptr(unsafe.Pointer(icoPtr)), imageIcon, 32, 32, lrLoadFromFile|lrDefaultSize)
			}
		}
	}

	if smallIcon != 0 {
		_, _, _ = procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, smallIcon)
	}
	if bigIcon != 0 {
		_, _, _ = procSendMessageW.Call(hwnd, wmSetIcon, iconBig, bigIcon)
	}
}

func copyToClipboard(text string) error {
	utf16Data, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}

	opened := false
	for i := 0; i < 8; i++ {
		if r, _, _ := procOpenClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !opened {
		return errors.New("failed to open clipboard")
	}
	defer procCloseClipboard.Call()

	_, _, _ = procEmptyClipboard.Call()

	byteLen := len(utf16Data) * 2
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, uintptr(byteLen))
	if hMem == 0 {
		return errors.New("GlobalAlloc failed")
	}

	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return errors.New("GlobalLock failed")
	}

	dst := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(utf16Data))
	copy(dst, utf16Data)
	_, _, _ = procGlobalUnlock.Call(hMem)

	if r, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem); r == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return errors.New("SetClipboardData failed")
	}
	return nil
}
