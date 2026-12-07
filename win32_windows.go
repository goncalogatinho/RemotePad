//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	pRegisterClassEx       = user32.NewProc("RegisterClassExW")
	pCreateWindowEx        = user32.NewProc("CreateWindowExW")
	pDefWindowProc         = user32.NewProc("DefWindowProcW")
	pGetMessage            = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessage       = user32.NewProc("DispatchMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pShowWindow            = user32.NewProc("ShowWindow")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pInvalidateRect        = user32.NewProc("InvalidateRect")
	pBeginPaint            = user32.NewProc("BeginPaint")
	pEndPaint              = user32.NewProc("EndPaint")
	pSetTimer              = user32.NewProc("SetTimer")
	pLoadCursor            = user32.NewProc("LoadCursorW")
	pCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	pAppendMenu            = user32.NewProc("AppendMenuW")
	pTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pMessageBox            = user32.NewProc("MessageBoxW")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pAdjustWindowRect      = user32.NewProc("AdjustWindowRect")
	pRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect    = user32.NewProc("CreateIconIndirect")
	pDestroyIcon           = user32.NewProc("DestroyIcon")
	pFillRect              = user32.NewProc("FillRect")
	pIsWindowVisible       = user32.NewProc("IsWindowVisible")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")
	pSendMessage           = user32.NewProc("SendMessageW")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pCreateFont             = gdi32.NewProc("CreateFontW")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pTextOut                = gdi32.NewProc("TextOutW")
	pGetTextExtent          = gdi32.NewProc("GetTextExtentPoint32W")
	pCreateBitmap           = gdi32.NewProc("CreateBitmap")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pDwmSetAttr      = dwmapi.NewProc("DwmSetWindowAttribute")
	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pRegOpenKeyEx    = advapi32.NewProc("RegOpenKeyExW")
	pRegSetValueEx   = advapi32.NewProc("RegSetValueExW")
	pRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	pRegDeleteValue  = advapi32.NewProc("RegDeleteValueW")
	pRegCloseKey     = advapi32.NewProc("RegCloseKey")
)

const (
	wmCreate      = 0x0001
	wmDestroy     = 0x0002
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmSetIcon     = 0x0080
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmApp         = 0x8000
	wmTray        = wmApp + 1
	swHide        = 0
	swShow        = 5
	swRestore     = 9
	wsOverlapped  = 0x00000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	cwUseDefault  = 0x80000000
	idcArrow      = 32512
	mfString      = 0x0000
	mfChecked     = 0x0008
	mfSeparator   = 0x0800
	tpmReturnCmd  = 0x0100
	tpmRightBtn   = 0x0002
	nimAdd        = 0
	nimModify     = 1
	nimDelete     = 2
	nifMessage    = 1
	nifIcon       = 2
	nifTip        = 4
	srcCopy       = 0x00CC0020
	transparent   = 1
	mbIconError   = 0x10
	hkeyCU        = 0x80000001
	keyRW         = 0x20019 | 0x0002
	regSZ         = 1
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type rect struct{ Left, Top, Right, Bottom int32 }

type paintStruct struct {
	Hdc         uintptr
	Erase       int32
	RcPaint     rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUID            [16]byte
	BalloonIcon     uintptr
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func rgb(r, g, b uint8) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

func msgBox(text string) {
	pMessageBox.Call(0, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16("RemotePad"))), mbIconError)
}

// singleInstance returns false if another RemotePad is already running.
func singleInstance() bool {
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(u16("Local\\RemotePad.SingleInstance"))))
	return h != 0 && err != syscall.ERROR_ALREADY_EXISTS
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func openRunKey() (uintptr, bool) {
	var k uintptr
	r, _, _ := pRegOpenKeyEx.Call(hkeyCU, uintptr(unsafe.Pointer(u16(runKey))), 0, keyRW, uintptr(unsafe.Pointer(&k)))
	return k, r == 0
}

func autostartEnabled() bool {
	k, ok := openRunKey()
	if !ok {
		return false
	}
	defer pRegCloseKey.Call(k)
	r, _, _ := pRegQueryValueEx.Call(k, uintptr(unsafe.Pointer(u16("RemotePad"))), 0, 0, 0, 0)
	return r == 0
}

func setAutostart(on bool, exe string) bool {
	k, ok := openRunKey()
	if !ok {
		return false
	}
	defer pRegCloseKey.Call(k)
	name := uintptr(unsafe.Pointer(u16("RemotePad")))
	if !on {
		r, _, _ := pRegDeleteValue.Call(k, name)
		return r == 0
	}
	val, _ := syscall.UTF16FromString(`"` + exe + `" -minimized`)
	r, _, _ := pRegSetValueEx.Call(k, name, 0, regSZ, uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
	return r == 0
}
