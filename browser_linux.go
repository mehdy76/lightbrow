package main

import (
	"github.com/abemedia/go-webview"
	"github.com/ebitengine/purego"
)

// GTK 3 functions, called without cgo through purego.
var (
	gtkBinGetChild          func(bin uintptr) uintptr
	gtkContainerAdd         func(container, widget uintptr)
	gtkContainerRemove      func(container, widget uintptr)
	gtkContainerSetBorder   func(container uintptr, width uint32)
	gtkBoxNew               func(orientation int32, spacing int32) uintptr
	gtkBoxPackStart         func(box, child uintptr, expand, fill bool, padding uint32)
	gtkBoxPackEnd           func(box, child uintptr, expand, fill bool, padding uint32)
	gtkButtonNewFromIcon    func(name string, size int32) uintptr
	gtkWidgetSetTooltipText func(widget uintptr, text string)
	gtkWidgetSetCanFocus    func(widget uintptr, can bool)
	gtkWidgetShowAll        func(widget uintptr)
	gtkWindowFullscreen     func(window uintptr)
	gObjectRef              func(obj uintptr) uintptr
	gObjectUnref            func(obj uintptr)
	gSignalConnectData      func(instance uintptr, signal string, handler, data, destroy uintptr, flags int32) uint64
)

const (
	gtkOrientationHorizontal = 0
	gtkOrientationVertical   = 1
	gtkIconSizeLargeToolbar  = 3
)

func loadGTK() {
	lib, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic("GTK 3 not found: " + err.Error())
	}
	reg := func(fn any, name string) { purego.RegisterLibFunc(fn, lib, name) }
	reg(&gtkBinGetChild, "gtk_bin_get_child")
	reg(&gtkContainerAdd, "gtk_container_add")
	reg(&gtkContainerRemove, "gtk_container_remove")
	reg(&gtkContainerSetBorder, "gtk_container_set_border_width")
	reg(&gtkBoxNew, "gtk_box_new")
	reg(&gtkBoxPackStart, "gtk_box_pack_start")
	reg(&gtkBoxPackEnd, "gtk_box_pack_end")
	reg(&gtkButtonNewFromIcon, "gtk_button_new_from_icon_name")
	reg(&gtkWidgetSetTooltipText, "gtk_widget_set_tooltip_text")
	reg(&gtkWidgetSetCanFocus, "gtk_widget_set_can_focus")
	reg(&gtkWidgetShowAll, "gtk_widget_show_all")
	reg(&gtkWindowFullscreen, "gtk_window_fullscreen")
	reg(&gObjectRef, "g_object_ref")
	reg(&gObjectUnref, "g_object_unref")
	reg(&gSignalConnectData, "g_signal_connect_data")
}

// newBrowser lets webview create its GTK window, then rearranges its content:
//
//	GtkWindow
//	└── vertical GtkBox
//	    ├── horizontal GtkBox (toolbar): [◀] [▶] ............ [✕]
//	    └── WebKitWebView (fills the remaining space)
func newBrowser() webview.WebView {
	w := webview.New(false)
	a := actions{w}
	loadGTK()

	win := uintptr(w.Window())

	// Detach the web view from the window to put it back below the toolbar.
	view := gtkBinGetChild(win)
	gObjectRef(view)
	gtkContainerRemove(win, view)

	vbox := gtkBoxNew(gtkOrientationVertical, 0)
	bar := gtkBoxNew(gtkOrientationHorizontal, 4)
	gtkContainerSetBorder(bar, 4)

	button := func(icon, tip string, onClick func()) uintptr {
		b := gtkButtonNewFromIcon(icon, gtkIconSizeLargeToolbar)
		gtkWidgetSetTooltipText(b, tip)
		gtkWidgetSetCanFocus(b, false) // keep keyboard focus on the page
		cb := purego.NewCallback(func(_, _ uintptr) uintptr { onClick(); return 0 })
		gSignalConnectData(b, "clicked", cb, 0, 0, 0)
		return b
	}
	gtkBoxPackStart(bar, button("go-previous", "Back", a.back), false, false, 0)
	gtkBoxPackStart(bar, button("go-next", "Forward", a.forward), false, false, 0)
	gtkBoxPackEnd(bar, button("window-close", "Close", a.close), false, false, 0)

	gtkBoxPackStart(vbox, bar, false, false, 0)
	gtkBoxPackStart(vbox, view, true, true, 0)
	gObjectUnref(view)

	gtkContainerAdd(win, vbox)
	gtkWidgetShowAll(win)
	gtkWindowFullscreen(win)
	return w
}
