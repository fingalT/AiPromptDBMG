//go:build windows

package clipboard

import (
	"syscall"
	"unsafe"
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procOpenClipboard    = modUser32.NewProc("OpenClipboard")
	procCloseClipboard   = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard   = modUser32.NewProc("EmptyClipboard")
	procSetClipboardData = modUser32.NewProc("SetClipboardData")
	procGlobalAlloc      = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock       = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock     = modKernel32.NewProc("GlobalUnlock")
	procGlobalFree       = modKernel32.NewProc("GlobalFree")
	procRtlMoveMemory    = modKernel32.NewProc("RtlMoveMemory")
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// WriteText 将文本写入系统剪贴板
func WriteText(text string) error {
	r0, _, _ := procOpenClipboard.Call(0)
	if r0 == 0 {
		return syscall.GetLastError()
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	utf16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}

	size := uintptr(len(utf16) * 2)

	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return syscall.GetLastError()
	}

	pMem, _, _ := procGlobalLock.Call(hMem)
	if pMem == 0 {
		procGlobalFree.Call(hMem)
		return syscall.GetLastError()
	}

	// 标准 Windows API 模式：通过 unsafe.Pointer 中转
	srcPtr := unsafe.Pointer(&utf16[0])
	procRtlMoveMemory.Call(pMem, uintptr(srcPtr), size)

	procGlobalUnlock.Call(hMem)

	ret, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem, 0)
	if ret == 0 {
		procGlobalFree.Call(hMem)
		return syscall.GetLastError()
	}
	return nil
}
