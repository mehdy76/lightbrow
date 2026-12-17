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
	procSetWindowLongPtr   = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProc     = user32.NewProc("CallWindowProcW")
	procGetWindowText      = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen   = user32.NewProc("GetWindowTextLengthW")
	procSetWindowText      = user32.NewProc("SetWindowTextW")
	procGetFocus           = user32.NewProc("GetFocus")
	procCreateFont         = gdi32.NewProc("CreateFontW")
	procGetModuleHandle    = kernel32.NewProc("GetModuleHandleW")
)

const (
	wsPopup      = 0x80000000
	wsOverlapped = 0x00CF0000 // WS_OVERLAPPEDWINDOW: title bar, borders, min/max
	cwUseDefault = 0x80000000
	wsVisible    = 0x10000000
	wsChild      = 0x40000000
	wsClipChild  = 0x02000000
	bsPushButton = 0x00000000
	wsBorder     = 0x00800000
	esAutoHScrl  = 0x0080
	wsExClient   = 0x00000200  // WS_EX_CLIENTEDGE
	gwlpWndProc  = ^uintptr(3) // GWLP_WNDPROC (-4)

	wmDestroy   = 0x0002
	wmSize      = 0x0005
	wmCommand   = 0x0111
	wmSetFont   = 0x0030
	wmKeyDown   = 0x0100
	wmChar      = 0x0102
	vkReturn    = 0x0D
	colorBtnFce = 15
	idcArrow    = 32512

	idFirstButton = 100 // button i has command id idFirstButton+i

	barHeight96 = 44 // toolbar height at 100% scaling
	btnWidth96  = 52
	margin96    = 4
	urlHeight96 = 28 // address field height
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
	buttons   []uintptr   // one per enabled button
	defs      []buttonDef // same order as buttons
	urlEdit   uintptr     // address field, 0 if disabled
	editProc  uintptr     // original window procedure of urlEdit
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
	left, right := m, r.Right-m-bw
	for i, b := range buttons {
		if defs[i].right {
			move(b, right, m, bw, bh)
			right -= m + bw
		} else {
			move(b, left, m, bw, bh)
			left += m + bw
		}
	}

	// The address field fills the space between left and right buttons.
	if urlEdit != 0 {
		eh := px(urlHeight96)
		move(urlEdit, left, (px(barHeight96)-eh)/2, max(right+bw-left, 0), eh)
	}

	// Child window created by webview to host WebView2.
	widget, _, _ := procFindWindowEx.Call(mainWnd, 0, strPtr("webview_widget"), 0)
	top := int32(0)
	if len(buttons) > 0 || urlEdit != 0 {
		top = px(barHeight96)
	}
	move(widget, 0, top, r.Right, r.Bottom-top)
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		if i := int(wp&0xFFFF) - idFirstButton; i >= 0 && i < len(defs) {
			if defs[i].name == "close" {
				procDestroyWindow.Call(hwnd) // WM_DESTROY then stops webview
			} else {
				defs[i].do(browserUI)
			}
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

// editWndProc subclasses the address field: Enter opens the typed address.
func editWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	if wp == vkReturn {
		switch msg {
		case wmKeyDown:
			browserUI.open(getText(hwnd))
			return 0
		case wmChar: // avoid the error beep
			return 0
		}
	}
	r, _, _ := procCallWindowProc.Call(editProc, hwnd, msg, wp, lp)
	return r
}

func getText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLen.Call(hwnd)
	buf := make([]uint16, n+1)
	procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func strPtr(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

// newBrowser creates our own window (full screen or normal) with a toolbar
// of native Windows buttons, then embeds WebView2 below the toolbar.
func newBrowser(c config) webview.WebView {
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

	mon, _, _ := procMonitorFromPoint.Call(0, 1 /* MONITOR_DEFAULTTOPRIMARY */)
	mi := monitorInfo{CbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	procGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))

	if c.fullscreen {
		// Primary screen size → borderless window covering it.
		r := mi.RcMonitor
		mainWnd, _, _ = procCreateWindowEx.Call(0,
			uintptr(unsafe.Pointer(className)), strPtr("lightbrow"),
			wsPopup|wsVisible|wsClipChild,
			uintptr(r.Left), uintptr(r.Top),
			uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
			0, 0, hInst, 0)
	} else {
		// Normal window; resized and centered once the DPI is known.
		mainWnd, _, _ = procCreateWindowEx.Call(0,
			uintptr(unsafe.Pointer(className)), strPtr("lightbrow"),
			wsOverlapped|wsClipChild,
			cwUseDefault, cwUseDefault, cwUseDefault, cwUseDefault,
			0, 0, hInst, 0)
	}

	if procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(mainWnd); dpi != 0 {
			scale = float64(dpi) / 96
		}
	}

	if !c.fullscreen {
		wa := mi.RcWork
		w, h := min(px(c.width), wa.Right-wa.Left), min(px(c.height), wa.Bottom-wa.Top)
		x, y := wa.Left+(wa.Right-wa.Left-w)/2, wa.Top+(wa.Bottom-wa.Top-h)/2
		procMoveWindow.Call(mainWnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0)
	}

	// "Segoe UI Symbol" font for the arrows, reload, home and the cross.
	font, _, _ := procCreateFont.Call(uintptr(int(-px(20))), 0, 0, 0, 400,
		0, 0, 0, 1 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0,
		strPtr("Segoe UI Symbol"))

	defs = c.buttons
	for i, d := range defs {
		b, _, _ := procCreateWindowEx.Call(0, strPtr("BUTTON"), strPtr(d.glyph),
			wsChild|wsVisible|bsPushButton, 0, 0, 0, 0, mainWnd, uintptr(idFirstButton+i), hInst, 0)
		procSendMessage.Call(b, wmSetFont, font, 1)
		buttons = append(buttons, b)
	}

	if c.urlbar {
		urlEdit, _, _ = procCreateWindowEx.Call(wsExClient, strPtr("EDIT"), strPtr(c.home),
			wsChild|wsVisible|wsBorder|esAutoHScrl, 0, 0, 0, 0, mainWnd, 0, hInst, 0)
		uiFont, _, _ := procCreateFont.Call(uintptr(int(-px(16))), 0, 0, 0, 400,
			0, 0, 0, 1, 0, 0, 5, 0, strPtr("Segoe UI"))
		procSendMessage.Call(urlEdit, wmSetFont, uiFont, 1)
		editProc, _, _ = procSetWindowLongPtr.Call(urlEdit, gwlpWndProc, syscall.NewCallback(editWndProc))
	}

	// WebView2 is embedded in our window instead of creating its own.
	w := webview.NewWindow(false, unsafe.Pointer(&mainWnd)) // pointer to the HWND
	browserUI = actions{w, c.home}
	if urlEdit != 0 {
		watchURL(w, func(url string) {
			if f, _, _ := procGetFocus.Call(); f != urlEdit { // don't overwrite what the user is typing
				procSetWindowText.Call(urlEdit, strPtr(url))
			}
		})
	}
	layout()
	procShowWindow.Call(mainWnd, 5 /* SW_SHOW */)
	return w
}
