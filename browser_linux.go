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
	gtkEntryNew             func() uintptr
	gtkEntrySetText         func(entry uintptr, text string)
	gtkEntryGetText         func(entry uintptr) string
	gtkWidgetHasFocus       func(widget uintptr) bool
	gtkWidgetGrabFocus      func(widget uintptr)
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
	reg(&gtkEntryNew, "gtk_entry_new")
	reg(&gtkEntrySetText, "gtk_entry_set_text")
	reg(&gtkEntryGetText, "gtk_entry_get_text")
	reg(&gtkWidgetHasFocus, "gtk_widget_has_focus")
	reg(&gtkWidgetGrabFocus, "gtk_widget_grab_focus")
	reg(&gObjectRef, "g_object_ref")
	reg(&gObjectUnref, "g_object_unref")
	reg(&gSignalConnectData, "g_signal_connect_data")
}

// newBrowser lets webview create its GTK window, then rearranges its content:
//
//	GtkWindow
//	└── vertical GtkBox
//	    ├── horizontal GtkBox (toolbar, if any): [◀] [▶] [↻] [⌂] [ url... ] [✕]
//	    └── WebKitWebView (fills the remaining space)
func newBrowser(c config) webview.WebView {
	w := webview.New(false)
	a := actions{w, c.home}
	loadGTK()

	win := uintptr(w.Window())

	// Detach the web view from the window to put it back below the toolbar.
	view := gtkBinGetChild(win)
	gObjectRef(view)
	gtkContainerRemove(win, view)

	vbox := gtkBoxNew(gtkOrientationVertical, 0)

	if len(c.buttons) > 0 || c.urlbar {
		bar := gtkBoxNew(gtkOrientationHorizontal, 4)
		gtkContainerSetBorder(bar, 4)
		for _, def := range c.buttons {
			b := gtkButtonNewFromIcon(def.icon, gtkIconSizeLargeToolbar)
			gtkWidgetSetTooltipText(b, def.tip)
			gtkWidgetSetCanFocus(b, false) // keep keyboard focus on the page
			do := def.do
			cb := purego.NewCallback(func(_, _ uintptr) uintptr { do(a); return 0 })
			gSignalConnectData(b, "clicked", cb, 0, 0, 0)
			if def.right {
				gtkBoxPackEnd(bar, b, false, false, 0)
			} else {
				gtkBoxPackStart(bar, b, false, false, 0)
			}
		}
		if c.urlbar {
			// Fills the space between the left buttons and the right ones.
			entry := gtkEntryNew()
			gtkEntrySetText(entry, c.home)
			cb := purego.NewCallback(func(_, _ uintptr) uintptr {
				a.open(gtkEntryGetText(entry))
				gtkWidgetGrabFocus(view) // back to the page
				return 0
			})
			gSignalConnectData(entry, "activate", cb, 0, 0, 0) // Enter key
			gtkBoxPackStart(bar, entry, true, true, 0)
			watchURL(w, func(url string) {
				if !gtkWidgetHasFocus(entry) { // don't overwrite what the user is typing
					gtkEntrySetText(entry, url)
				}
			})
		}
		gtkBoxPackStart(vbox, bar, false, false, 0)
	}

	gtkBoxPackStart(vbox, view, true, true, 0)
	gObjectUnref(view)

	gtkContainerAdd(win, vbox)
	gtkWidgetShowAll(win)
	if c.fullscreen {
		gtkWindowFullscreen(win)
	} else {
		w.SetSize(c.width, c.height, webview.HintNone)
	}
	return w
}
