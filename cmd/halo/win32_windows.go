package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	pRegisterClassEx       = user32.NewProc("RegisterClassExW")
	pCreateWindowEx        = user32.NewProc("CreateWindowExW")
	pDefWindowProc         = user32.NewProc("DefWindowProcW")
	pGetMessage            = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessage       = user32.NewProc("DispatchMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pPostMessage           = user32.NewProc("PostMessageW")
	pSendMessage           = user32.NewProc("SendMessageW")
	pShowWindow            = user32.NewProc("ShowWindow")
	pSetWindowPos          = user32.NewProc("SetWindowPos")
	pGetWindowRect         = user32.NewProc("GetWindowRect")
	pUpdateLayeredWindow   = user32.NewProc("UpdateLayeredWindow")
	pSetTimer              = user32.NewProc("SetTimer")
	pKillTimer             = user32.NewProc("KillTimer")
	pLoadCursor            = user32.NewProc("LoadCursorW")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pReleaseCapture        = user32.NewProc("ReleaseCapture")
	pTrackMouseEvent       = user32.NewProc("TrackMouseEvent")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pMonitorFromPoint      = user32.NewProc("MonitorFromPoint")
	pMonitorFromRect       = user32.NewProc("MonitorFromRect")
	pGetMonitorInfo        = user32.NewProc("GetMonitorInfoW")
	pGetDpiForWindow       = user32.NewProc("GetDpiForWindow")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pSetDpiContext         = user32.NewProc("SetProcessDpiAwarenessContext")
	pRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
	pFindWindow            = user32.NewProc("FindWindowW")
	pCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	pAppendMenu            = user32.NewProc("AppendMenuW")
	pTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pMessageBox            = user32.NewProc("MessageBoxW")
	pCreateIconIndirect    = user32.NewProc("CreateIconIndirect")
	pDestroyIcon           = user32.NewProc("DestroyIcon")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")

	pCreateMutex       = kernel32.NewProc("CreateMutexW")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pGetCurrentProcess = kernel32.NewProc("GetCurrentProcess")
	pSetWorkingSet     = kernel32.NewProc("SetProcessWorkingSetSize")
	pGetProcAddress    = kernel32.NewProc("GetProcAddress")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")

	pRegSetKeyValue    = advapi32.NewProc("RegSetKeyValueW")
	pRegDeleteKeyValue = advapi32.NewProc("RegDeleteKeyValueW")
	pRegGetValue       = advapi32.NewProc("RegGetValueW")
)

type (
	point struct{ X, Y int32 }
	size  struct{ W, H int32 }
	rect  struct{ L, T, R, B int32 }

	wndClassEx struct {
		Size, Style                        uint32
		WndProc                            uintptr
		ClsExtra, WndExtra                 int32
		Instance, Icon, Cursor, Background uintptr
		MenuName, ClassName                *uint16
		IconSm                             uintptr
	}
	msg struct {
		Hwnd           uintptr
		Message        uint32
		WParam, LParam uintptr
		Time           uint32
		Pt             point
		_              uint32
	}
	trackMouse struct {
		Size, Flags uint32
		Hwnd        uintptr
		Hover       uint32
	}
	monitorInfo struct {
		Size          uint32
		Monitor, Work rect
		Flags         uint32
	}
	bitmapInfo struct {
		Size                   uint32
		W, H                   int32
		Planes, Bits           uint16
		Compression, SizeImage uint32
		XPels, YPels           int32
		ClrUsed, ClrImportant  uint32
		Colors                 [1]uint32
	}
	iconInfo struct {
		Icon        int32
		XHot, YHot  uint32
		Mask, Color uintptr
	}
	notifyIcon struct {
		Size             uint32
		Hwnd             uintptr
		ID, Flags, CbMsg uint32
		Icon             uintptr
		Tip              [128]uint16
		State, StateMask uint32
		Info             [256]uint16
		Version          uint32
		InfoTitle        [64]uint16
		InfoFlags        uint32
		Guid             [16]byte
		BalloonIcon      uintptr
	}
)

// Compile-time check that the structure matches the 64-bit Windows layout.
var _ = [1]struct{}{}[unsafe.Sizeof(notifyIcon{})-976]
var _ = [1]struct{}{}[unsafe.Sizeof(wndClassEx{})-80]
var _ = [1]struct{}{}[unsafe.Sizeof(msg{})-48]

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

// ptr passes a pointer to Windows. Parking it in keep forces the value onto the
// heap (stacks can move when Windows calls back into us) and keeps it alive.
func ptr[T any](p *T) uintptr {
	keep[keepAt%uint32(len(keep))] = unsafe.Pointer(p)
	keepAt++
	return uintptr(unsafe.Pointer(p))
}

var (
	keep   [256]unsafe.Pointer
	keepAt uint32
)

func signed(v int32) uintptr { return uintptr(int64(v)) }

// dib copies BGRA pixels into a new top-down 32-bit bitmap.
func dib(dc uintptr, w, h int, pix []byte) uintptr {
	bi := bitmapInfo{Size: 40, W: int32(w), H: -int32(h), Planes: 1, Bits: 32}
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, ptr(&bi), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp != 0 && bits != nil {
		copy(unsafe.Slice((*byte)(bits), len(pix)), pix)
	}
	return bmp
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const hkcu = 0x80000001

func autostart() bool {
	r, _, _ := pRegGetValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("Halo")), 0x2, 0, 0, 0)
	return r == 0
}

func setAutostart(cmd string) bool {
	if cmd == "" {
		r, _, _ := pRegDeleteKeyValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("Halo")))
		return r == 0
	}
	v, _ := syscall.UTF16FromString(cmd)
	r, _, _ := pRegSetKeyValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("Halo")), 1, ptr(&v[0]), uintptr(len(v)*2))
	return r == 0
}
