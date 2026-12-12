package main

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	singleInstanceMutexName = `Local\PromptStudio_SingleInstance_Mutex_v1`
	appWindowTitle          = "提示词工程"

	swShow    = 5
	swRestore = 9
)

var (
	kernel32DLL                  = windows.NewLazySystemDLL("kernel32.dll")
	user32DLL                    = windows.NewLazySystemDLL("user32.dll")
	procCreateMutexW             = kernel32DLL.NewProc("CreateMutexW")
	procGetCurrentThreadId       = kernel32DLL.NewProc("GetCurrentThreadId")
	procFindWindowW              = user32DLL.NewProc("FindWindowW")
	procShowWindow               = user32DLL.NewProc("ShowWindow")
	procIsIconic                 = user32DLL.NewProc("IsIconic")
	procSetForegroundWindow      = user32DLL.NewProc("SetForegroundWindow")
	procBringWindowToTop         = user32DLL.NewProc("BringWindowToTop")
	procGetForegroundWindow      = user32DLL.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32DLL.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput        = user32DLL.NewProc("AttachThreadInput")
)

// acquireSingleInstance creates a named Windows mutex and verifies whether it
// already existed. Calling CreateMutexW directly ensures GetLastError()
// (ERROR_ALREADY_EXISTS) is always inspected regardless of x/sys wrapper versions.
func acquireSingleInstance() (windows.Handle, bool) {
	return acquireNamedSingleInstance(singleInstanceMutexName)
}

func acquireNamedSingleInstance(mutexName string) (windows.Handle, bool) {
	namePtr, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return 0, true
	}

	r1, _, lastErr := procCreateMutexW.Call(
		0,
		0,
		uintptr(unsafe.Pointer(namePtr)),
	)
	handle := windows.Handle(r1)
	if handle == 0 {
		// If mutex creation failed due to access denied (another instance owns it),
		// treat as already running; otherwise fail open.
		if errors.Is(lastErr, windows.ERROR_ACCESS_DENIED) {
			return 0, false
		}
		return 0, true
	}

	if errors.Is(lastErr, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(handle)
		return 0, false
	}

	return handle, true
}

func focusExistingWindow() {
	titlePtr, err := windows.UTF16PtrFromString(appWindowTitle)
	if err != nil {
		return
	}

	// Retry briefly in case the first instance just started and hasn't finished
	// creating its top-level window yet.
	var hwnd uintptr
	for i := 0; i < 10; i++ {
		hwnd, _, _ = procFindWindowW.Call(0, uintptr(unsafe.Pointer(titlePtr)))
		if hwnd != 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if hwnd == 0 {
		return
	}

	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
	} else {
		_, _, _ = procShowWindow.Call(hwnd, swShow)
	}

	fgHwnd, _, _ := procGetForegroundWindow.Call()
	curTid, _, _ := procGetCurrentThreadId.Call()
	var fgTid uintptr
	if fgHwnd != 0 {
		fgTid, _, _ = procGetWindowThreadProcessId.Call(fgHwnd, 0)
	}

	attached := false
	if fgTid != 0 && fgTid != curTid {
		if ok, _, _ := procAttachThreadInput.Call(curTid, fgTid, 1); ok != 0 {
			attached = true
		}
	}

	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetForegroundWindow.Call(hwnd)

	if attached {
		_, _, _ = procAttachThreadInput.Call(curTid, fgTid, 0)
	}
}
