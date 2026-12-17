// lightbrow: minimal web browser.
// A native toolbar at the top (Back, Forward, Reload, Home, optional address
// bar, Close), the website below.
//
// Usage: lightbrow [options] https://qwant.fr
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/abemedia/go-webview"
	_ "github.com/abemedia/go-webview/embedded" // embeds libwebview (.so / .dll)
)

// Toolbar button actions, shared by all operating systems.
// home is the URL given on the command line.
type actions struct {
	w    webview.WebView
	home string
}

func (a actions) back()    { a.w.Eval("history.back()") }
func (a actions) forward() { a.w.Eval("history.forward()") }
func (a actions) reload()  { a.w.Eval("location.reload()") }
func (a actions) goHome()  { a.w.Navigate(a.home) }
func (a actions) close()   { a.w.Terminate() }

// open navigates to an address typed in the URL bar.
func (a actions) open(addr string) {
	if addr = normalizeURL(addr); addr != "https://" {
		a.w.Navigate(addr)
	}
}

// normalizeURL adds https:// when the scheme is omitted.
func normalizeURL(s string) string {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	return s
}

// urlWatcherJS reports the page address to Go on each page load and on
// in-page navigations (history API, #anchors). Top frame only.
const urlWatcherJS = `(function () {
	if (window.top !== window) return;
	const report = () => { try { window.__lightbrowURL(location.href); } catch (e) {} };
	for (const k of ["pushState", "replaceState"]) {
		const orig = history[k];
		history[k] = function () { const r = orig.apply(this, arguments); report(); return r; };
	}
	addEventListener("popstate", report);
	addEventListener("hashchange", report);
	report();
})();`

// watchURL calls show, on the UI thread, every time the page address changes.
// It must be called before the first Navigate.
func watchURL(w webview.WebView, show func(url string)) {
	w.Bind("__lightbrowURL", func(url string) { w.Dispatch(func() { show(url) }) })
	w.Init(urlWatcherJS)
}

// buttonDef describes a toolbar button. Buttons are shown in this order;
// right ones are packed against the right edge.
type buttonDef struct {
	name  string // name used in -buttons
	tip   string // tooltip
	icon  string // GTK icon name (Linux)
	glyph string // button text (Windows)
	right bool
	do    func(actions)
}

var buttonDefs = []buttonDef{
	{"back", "Back", "go-previous", "◀", false, actions.back},
	{"forward", "Forward", "go-next", "▶", false, actions.forward},
	{"reload", "Reload", "view-refresh", "↻", false, actions.reload},
	{"home", "Home", "go-home", "⌂", false, actions.goHome},
	{"close", "Close", "window-close", "✕", true, actions.close},
}

// config holds the command-line options.
type config struct {
	home          string
	fullscreen    bool
	urlbar        bool        // show an editable address field in the toolbar
	width, height int         // window size when not full screen
	buttons       []buttonDef // enabled buttons, in display order
}

func parseArgs() config {
	var names []string
	for _, b := range buttonDefs {
		names = append(names, b.name)
	}
	all := strings.Join(names, ",")

	var c config
	buttons := flag.String("buttons", all, "comma-separated toolbar buttons among: "+all+
		"\n(empty and no -urlbar: no toolbar)")
	flag.BoolVar(&c.fullscreen, "fullscreen", true, "full screen window; -fullscreen=false for a normal window")
	flag.BoolVar(&c.urlbar, "urlbar", false, "show the address bar in the toolbar")
	flag.IntVar(&c.width, "width", 1280, "window width when not full screen")
	flag.IntVar(&c.height, "height", 800, "window height when not full screen")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lightbrow [options] <url>\n\noptions:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}
	c.home = normalizeURL(flag.Arg(0))

	enabled := map[string]bool{}
	for _, n := range strings.Split(*buttons, ",") {
		if n = strings.TrimSpace(strings.ToLower(n)); n == "" {
			continue
		}
		if !strings.Contains(","+all+",", ","+n+",") {
			fmt.Fprintf(os.Stderr, "unknown button %q (valid: %s)\n", n, all)
			os.Exit(1)
		}
		enabled[n] = true
	}
	for _, b := range buttonDefs {
		if enabled[b.name] {
			c.buttons = append(c.buttons, b)
		}
	}
	return c
}

func main() {
	c := parseArgs()

	// newBrowser (OS-specific) creates the window,
	// the native toolbar and the web view below it.
	w := newBrowser(c)
	defer w.Destroy()

	w.SetTitle("lightbrow")
	w.Navigate(c.home)
	w.Run()
}
