//go:build windows

package main

import (
	"fmt"
	"math"
	"os"
	"syscall"
	"unsafe"
)

// Palette: near-black with a single dusty pink.
var (
	colBg     = [3]float64{10, 10, 11}
	colPink   = [3]float64{201, 143, 163}
	colLog    = rgb(125, 100, 112)
	colDim    = rgb(110, 85, 96)
	colLine   = rgb(30, 25, 27)
	colBadgeT = rgb(26, 15, 20)
)

const (
	menuShow = 1 + iota
	menuAutostart
	menuQuit
	logLines = 5
)

type uiApp struct {
	sh        *Shared
	hwnd      uintptr
	inst      uintptr
	grid      []Tile
	scale     float64
	ts        int32 // tile size in px
	w, h      int32 // client size
	memDC     uintptr
	memBmp    uintptr
	font      uintptr
	brushes   map[int]uintptr
	iconLive  uintptr
	iconIdle  uintptr
	trayLive  bool
	trayAdded bool
	frame     int
	hidOnce   bool
	exe       string
	taskbarRe uint32
}

var app *uiApp

func (a *uiApp) sc(v float64) int32 { return int32(math.Round(v * a.scale)) }

// layout returns the y positions of each band.
func (a *uiApp) layout() (canvasX, canvasY, hintY, sep1, logY, lineH, sep2, footY int32) {
	cw := a.ts * gridW
	canvasX = (a.w - cw) / 2
	canvasY = a.sc(16)
	hintY = canvasY + a.ts*gridH + a.sc(10)
	sep1 = hintY + a.sc(26)
	logY = sep1 + a.sc(6)
	lineH = a.sc(16)
	sep2 = logY + lineH*logLines + a.sc(6)
	footY = sep2 + a.sc(7)
	return
}

func pinkBrushColor(alpha float64) uintptr {
	c := func(i int) uint8 { return uint8(colBg[i] + (colPink[i]-colBg[i])*alpha) }
	return rgb(c(0), c(1), c(2))
}

func (a *uiApp) brush(alpha float64) uintptr {
	k := int(math.Round(alpha * 100))
	if b, ok := a.brushes[k]; ok {
		return b
	}
	b, _, _ := pCreateSolidBrush.Call(pinkBrushColor(float64(k) / 100))
	a.brushes[k] = b
	return b
}

func (a *uiApp) fill(x0, y0, x1, y1 int32, br uintptr) {
	r := rect{x0, y0, x1, y1}
	pFillRect.Call(a.memDC, uintptr(unsafe.Pointer(&r)), br)
}

func (a *uiApp) text(x, y int32, s string, color uintptr) {
	pSetTextColor.Call(a.memDC, color)
	p, _ := syscall.UTF16FromString(s)
	pTextOut.Call(a.memDC, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)-1))
}

func (a *uiApp) textW(s string) int32 {
	p, _ := syscall.UTF16FromString(s)
	var sz struct{ CX, CY int32 }
	pGetTextExtent.Call(a.memDC, uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)-1), uintptr(unsafe.Pointer(&sz)))
	return sz.CX
}

func (a *uiApp) paint() {
	snap := a.sh.Snap()
	live := snap.Slot >= 0
	cx, cy, hintY, sep1, logY, lineH, sep2, footY := a.layout()

	a.fill(0, 0, a.w, a.h, a.brush(0))
	for i, t := range a.grid {
		x, y := int32(i%gridW), int32(i/gridW)
		alpha := TileAlpha(t, live, snap.State, a.frame*2)
		if t.Region == regNone {
			alpha = 0.035
		}
		x0, y0 := cx+x*a.ts+1, cy+y*a.ts+1
		a.fill(x0, y0, x0+a.ts-1, y0+a.ts-1, a.brush(alpha))
	}

	hint := snap.Hint
	switch {
	case !live:
		hint = "connect an xbox controller"
	case hint == "":
		hint = "press a button"
	}
	a.text((a.w-a.textW(hint))/2, hintY, hint, pinkBrushColor(1))

	lb, _, _ := pCreateSolidBrush.Call(colLine)
	a.fill(0, sep1, a.w, sep1+1, lb)
	a.fill(0, sep2, a.w, sep2+1, lb)
	pDeleteObject.Call(lb)

	logs := snap.Logs
	if len(logs) > logLines {
		logs = logs[len(logs)-logLines:]
	}
	maxW := a.w - a.sc(28)
	for i, l := range logs {
		if a.textW(l) > maxW {
			r := []rune(l)
			for len(r) > 1 && a.textW(string(r)+"…") > maxW {
				r = r[:len(r)-1]
			}
			l = string(r) + "…"
		}
		a.text(a.sc(14), logY+int32(i)*lineH, l, colLog)
	}

	bx, bw := a.sc(12), a.sc(24)
	a.fill(bx, footY, bx+bw, footY+a.sc(16), a.brush(1))
	a.text(bx+(bw-a.textW("RP"))/2, footY+a.sc(1), "RP", colBadgeT)

	status := "waiting for pad · sending neutral"
	if live {
		status = fmt.Sprintf("pad xbox #%d", snap.Slot+1)
		if snap.DS4 != "" {
			status += " · " + snap.DS4
		}
	}
	a.text((a.w-a.textW(status))/2, footY+a.sc(1), status, colDim)
	dot := "○ idle"
	if live {
		dot = "● live"
	}
	a.text(a.w-a.sc(12)-a.textW(dot), footY+a.sc(1), dot, pinkBrushColor(1))
}

// makeIcon draws the gamepad silhouette into a 32x32 icon.
func makeIcon(live bool) uintptr {
	const n = 32
	body := bodyOutline()
	k := float64(canvasW) / n
	off := (n - float64(canvasH)/k) / 2
	px := make([]byte, n*n*4)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			r := regionAt(pt{(float64(x) + 0.5) * k, (float64(y) - off + 0.5) * k}, body)
			var c [3]float64
			var al byte
			switch {
			case r == regNone:
				continue
			case r == regBody && live:
				c, al = colPink, 170
			case r == regBody:
				c, al = [3]float64{120, 110, 115}, 150
			case live:
				c, al = [3]float64{255, 214, 226}, 255
			default:
				c, al = [3]float64{70, 62, 66}, 255
			}
			i := (y*n + x) * 4
			px[i], px[i+1], px[i+2], px[i+3] = byte(c[2]), byte(c[1]), byte(c[0]), al
		}
	}
	color, _, _ := pCreateBitmap.Call(n, n, 1, 32, uintptr(unsafe.Pointer(&px[0])))
	mask := make([]byte, n*n/8)
	maskBmp, _, _ := pCreateBitmap.Call(n, n, 1, 1, uintptr(unsafe.Pointer(&mask[0])))
	ii := iconInfo{FIcon: 1, HbmMask: maskBmp, HbmColor: color}
	h, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(color)
	pDeleteObject.Call(maskBmp)
	return h
}

func (a *uiApp) tray(op uintptr, live bool) {
	d := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: wmTray}
	d.Size = uint32(unsafe.Sizeof(d))
	d.Icon = a.iconIdle
	tip := "RemotePad · waiting for pad"
	if live {
		d.Icon = a.iconLive
		tip = "RemotePad · live"
	}
	t, _ := syscall.UTF16FromString(tip)
	copy(d.Tip[:], t)
	pShellNotifyIcon.Call(op, uintptr(unsafe.Pointer(&d)))
	a.trayLive = live
}

func (a *uiApp) show() {
	pShowWindow.Call(a.hwnd, swShow)
	pShowWindow.Call(a.hwnd, swRestore)
	pSetForegroundWindow.Call(a.hwnd)
}

func (a *uiApp) menu() {
	m, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(m)
	pAppendMenu.Call(m, mfString, menuShow, uintptr(unsafe.Pointer(u16("Show RemotePad"))))
	flags := uintptr(mfString)
	if autostartEnabled() {
		flags |= mfChecked
	}
	pAppendMenu.Call(m, flags, menuAutostart, uintptr(unsafe.Pointer(u16("Start with Windows"))))
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	pAppendMenu.Call(m, mfString, menuQuit, uintptr(unsafe.Pointer(u16("Quit"))))
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmReturnCmd|tpmRightBtn, uintptr(p.X), uintptr(p.Y), 0, a.hwnd, 0)
	a.command(cmd)
}

func (a *uiApp) command(id uintptr) {
	switch id {
	case menuShow:
		a.show()
	case menuAutostart:
		on := !autostartEnabled()
		if setAutostart(on, a.exe) {
			if on {
				a.sh.Log("info", "start with windows: on")
			} else {
				a.sh.Log("info", "start with windows: off")
			}
		} else {
			a.sh.Log("error", "could not change start with windows")
		}
	case menuQuit:
		pDestroyWindow.Call(a.hwnd)
	}
}

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	a := app
	switch uint32(m) {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		a.paint()
		pBitBlt.Call(hdc, 0, 0, uintptr(a.w), uintptr(a.h), a.memDC, 0, 0, srcCopy)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmTimer:
		a.frame++
		live := a.sh.Snap().Slot >= 0
		if live != a.trayLive {
			a.tray(nimModify, live)
		}
		if v, _, _ := pIsWindowVisible.Call(hwnd); v != 0 {
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmTray:
		switch uint32(lp) & 0xFFFF {
		case wmLButtonUp:
			a.show()
		case wmRButtonUp:
			a.menu()
		}
		return 0
	case wmCommand:
		a.command(wp & 0xFFFF)
		return 0
	case wmClose:
		pShowWindow.Call(hwnd, swHide)
		if !a.hidOnce {
			a.hidOnce = true
			a.sh.Log("info", "still running in the tray · right-click it to quit")
		}
		return 0
	case wmDestroy:
		a.tray(nimDelete, false)
		pPostQuitMessage.Call(0)
		return 0
	}
	if a != nil && a.taskbarRe != 0 && uint32(m) == a.taskbarRe {
		a.tray(nimAdd, a.trayLive) // Explorer restarted
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
	return r
}

// runUI creates the window and pumps messages until Quit.
func runUI(sh *Shared, minimized bool) error {
	user32.NewProc("SetProcessDPIAware").Call()
	dpi := uintptr(96)
	if p := user32.NewProc("GetDpiForSystem"); p.Find() == nil {
		dpi, _, _ = p.Call()
	}
	exe, _ := os.Executable()
	a := &uiApp{sh: sh, grid: BuildGrid(), brushes: map[int]uintptr{}, exe: exe}
	a.scale = float64(dpi) / 96
	a.ts = int32(math.Max(6, math.Round(6*a.scale)))
	app = a
	a.w = a.ts*gridW + a.sc(28)
	_, _, _, _, _, _, _, footY := a.layout()
	a.h = footY + a.sc(24)

	a.inst, _, _ = pGetModuleHandle.Call(0)
	a.iconLive, a.iconIdle = makeIcon(true), makeIcon(false)
	cursor, _, _ := pLoadCursor.Call(0, idcArrow)
	wc := wndClassEx{
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  a.inst,
		Icon:      a.iconLive,
		IconSm:    a.iconLive,
		Cursor:    cursor,
		ClassName: u16("RemotePadWindow"),
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %v", e)
	}
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	wr := rect{0, 0, a.w, a.h}
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&wr)), style, 0)
	hwnd, _, e := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(wc.ClassName)),
		uintptr(unsafe.Pointer(u16("RemotePad"))), style,
		cwUseDefault, cwUseDefault, uintptr(wr.Right-wr.Left), uintptr(wr.Bottom-wr.Top),
		0, 0, a.inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", e)
	}
	a.hwnd = hwnd
	dark := int32(1)
	pDwmSetAttr.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4) // immersive dark title bar

	screen, _, _ := pGetDC.Call(hwnd)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	a.memBmp, _, _ = pCreateCompatibleBitmap.Call(screen, uintptr(a.w), uintptr(a.h))
	pReleaseDC.Call(hwnd, screen)
	pSelectObject.Call(a.memDC, a.memBmp)
	a.font, _, _ = pCreateFont.Call(uintptr(-a.sc(13)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 49,
		uintptr(unsafe.Pointer(u16("Consolas"))))
	pSelectObject.Call(a.memDC, a.font)
	pSetBkMode.Call(a.memDC, transparent)

	a.taskbarRe = func() uint32 {
		r, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(u16("TaskbarCreated"))))
		return uint32(r)
	}()
	a.tray(nimAdd, false)
	pSetTimer.Call(hwnd, 1, 33, 0)
	if minimized {
		a.hidOnce = true
	} else {
		pShowWindow.Call(hwnd, swShow)
	}

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}
