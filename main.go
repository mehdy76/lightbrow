// lightbrow: minimal full-screen web browser.
// A native toolbar at the top (Back, Forward, Close), the website below.
//
// Usage: lightbrow https://qwant.fr
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/abemedia/go-webview"
	_ "github.com/abemedia/go-webview/embedded" // embeds libwebview (.so / .dll)
)

// Toolbar button actions, shared by all operating systems.
type actions struct{ w webview.WebView }

func (a actions) back()    { a.w.Eval("history.back()") }
func (a actions) forward() { a.w.Eval("history.forward()") }
func (a actions) close()   { a.w.Terminate() }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: lightbrow <url>")
		os.Exit(1)
	}
	url := os.Args[1]
	if !strings.Contains(url, "://") {
		url = "https://" + url
	}

	// newBrowser (OS-specific) creates the full-screen window,
	// the native toolbar and the web view below it.
	w := newBrowser()
	defer w.Destroy()

	w.SetTitle("lightbrow")
	w.Navigate(url)
	w.Run()
}
