package main

import (
	"syscall"
	"unsafe"

	"github.com/abemedia/go-webview"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procSetDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetDpiForWindow    = user32.NewProc("GetDpiForWindow")
	procRegisterClassEx    = user32.NewProc("RegisterClassExW")
	procCreateWindowEx     = user32.NewProc("CreateWindowExW")
	procDefWindowProc      = user32.NewProc("DefWindowProcW")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procShowWindow         = user32.NewProc("ShowWindow")
	procMoveWindow         = user32.NewProc("MoveWindow")
	procFindWindowEx       = user32.NewProc("FindWindowExW")
	procGetClientRect      = user32.NewProc("GetClientRect")
	procMonitorFromPoint   = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfo     = user32.NewProc("GetMonitorInfoW")
	procSendMessage        = user32.NewProc("SendMessageW")
	procLoadCursor         = user32.NewProc("LoadCursorW")
	procGetSysColorBrush   = user32.NewProc("GetSysColorBrush")
	procCreateFont         = gdi32.NewProc("CreateFontW")
	procGetModuleHandle    = kernel32.NewProc("GetModuleHandleW")
)

const (
	wsPopup      = 0x80000000
	wsVisible    = 0x10000000
	wsChild      = 0x40000000
	wsClipChild  = 0x02000000
	bsPushButton = 0x00000000

	wmDestroy   = 0x0002
	wmSize      = 0x0005
	wmCommand   = 0x0111
	wmSetFont   = 0x0030
	colorBtnFce = 15
	idcArrow    = 32512

	idBack    = 1
	idForward = 2
	idClose   = 3

	barHeight96 = 44 // toolbar height at 100% scaling
	btnWidth96  = 52
	margin96    = 4
)

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type rect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

var (
	mainWnd   uintptr
	buttons   [3]uintptr
	browserUI actions
	scale     = 1.0
)

// px converts a size at 96 DPI to the current screen scaling.
func px(v int) int32 { return int32(float64(v) * scale) }

// layout places the buttons in the toolbar and the web view below it.
func layout() {
	var r rect
	procGetClientRect.Call(mainWnd, uintptr(unsafe.Pointer(&r)))
	m, bw, bh := px(margin96), px(btnWidth96), px(barHeight96)-2*px(margin96)

	move := func(h uintptr, x, y, w, hh int32) {
		if h != 0 {
			procMoveWindow.Call(h, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), 1)
		}
	}
	move(buttons[0], m, m, bw, bh)
	move(buttons[1], 2*m+bw, m, bw, bh)
	move(buttons[2], r.Right-m-bw, m, bw, bh)

	// Child window created by webview to host WebView2.
	widget, _, _ := procFindWindowEx.Call(mainWnd, 0, strPtr("webview_widget"), 0)
	top := px(barHeight96)
	move(widget, 0, top, r.Right, r.Bottom-top)
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch wp & 0xFFFF {
		case idBack:
			browserUI.back()
		case idForward:
			browserUI.forward()
		case idClose:
			procDestroyWindow.Call(hwnd)
		}
		return 0
	case wmSize:
		layout()
		return 0
	case wmDestroy: // ✕ button or Alt+F4
		browserUI.close()
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func strPtr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

// newBrowser creates our own full-screen window with a toolbar of native
// Windows buttons, then embeds WebView2 below the toolbar.
func newBrowser() webview.WebView {
	// Per-monitor v2 DPI awareness (-4): sharp rendering at 125%, 150%, etc.
	if procSetDpiAwarenessCtx.Find() == nil {
		procSetDpiAwarenessCtx.Call(^uintptr(4 - 1))
	}

	hInst, _, _ := procGetModuleHandle.Call(0)
	cursor, _, _ := procLoadCursor.Call(0, idcArrow)
	bg, _, _ := procGetSysColorBrush.Call(colorBtnFce)
	className, _ := syscall.UTF16PtrFromString("lightbrow")
	wc := wndClassEx{
		LpfnWndProc:   syscall.NewCallback(wndProc),
		HInstance:     hInst,
		HCursor:       cursor,
		HbrBackground: bg,
		LpszClassName: className,
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	// Primary screen size → borderless window covering it.
	mon, _, _ := procMonitorFromPoint.Call(0, 1 /* MONITOR_DEFAULTTOPRIMARY */)
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	procGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))
	r := mi.RcMonitor

	mainWnd, _, _ = procCreateWindowEx.Call(0,
		uintptr(unsafe.Pointer(className)), strPtr("lightbrow"),
		wsPopup|wsVisible|wsClipChild,
		uintptr(r.Left), uintptr(r.Top),
		uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		0, 0, hInst, 0)

	if procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(mainWnd); dpi != 0 {
			scale = float64(dpi) / 96
		}
	}

	// "Segoe UI Symbol" font for the arrows and the cross.
	font, _, _ := procCreateFont.Call(uintptr(int(-px(20))), 0, 0, 0, 400,
		0, 0, 0, 1 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0,
		strPtr("Segoe UI Symbol"))

	labels := []struct {
		text string
		id   uintptr
	}{{"◀", idBack}, {"▶", idForward}, {"✕", idClose}}
	for i, l := range labels {
		buttons[i], _, _ = procCreateWindowEx.Call(0, strPtr("BUTTON"), strPtr(l.text),
			wsChild|wsVisible|bsPushButton, 0, 0, 0, 0, mainWnd, l.id, hInst, 0)
		procSendMessage.Call(buttons[i], wmSetFont, font, 1)
	}

	// WebView2 is embedded in our window instead of creating its own.
	w := webview.NewWindow(false, unsafe.Pointer(&mainWnd)) // pointer to the HWND
	browserUI = actions{w}
	layout()
	procShowWindow.Call(mainWnd, 5 /* SW_SHOW */)
	return w
}
