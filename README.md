# lightbrow

Minimal web browser (full screen by default): one web page, with a native toolbar on top containing only ◀ Back, ▶ Forward, ↻ Reload, ⌂ Home (back to the URL given at start) and ✕ Close.

```bash
./lightbrow https://qwant.fr        # Linux
lightbrow.exe https://qwant.fr      # Windows
```

If the scheme is omitted, `https://` is added (`./lightbrow qwant.fr`).

To quit: ✕ button in the top-right corner (or Alt+F4).

## Options

Options go **before** the URL.

| Option              | Default                            | Description                                                   |
|---------------------|------------------------------------|---------------------------------------------------------------|
| `-buttons=LIST`     | `back,forward,reload,home,close`   | Toolbar buttons to show, comma-separated. Empty (and no `-urlbar`): no toolbar. |
| `-urlbar`          | hidden                             | Show an address bar (current URL; type an address + Enter).   |
| `-fullscreen=false` | full screen                        | Open a normal window (title bar, resizable) instead.          |
| `-width=N`          | `1280`                             | Window width when not full screen.                            |
| `-height=N`         | `800`                              | Window height when not full screen.                           |

```bash
./lightbrow -buttons=back,home https://qwant.fr          # only Back and Home
./lightbrow -buttons= https://qwant.fr                   # no toolbar (quit with Alt+F4)
./lightbrow -fullscreen=false -width=1024 -height=768 qwant.fr
./lightbrow -urlbar https://qwant.fr                     # with address bar
```

## Download

Prebuilt binaries are attached to each [GitHub release](../../releases):

| File                           | Platform              |
|--------------------------------|-----------------------|
| `lightbrow-linux-amd64`        | Linux x86-64          |
| `lightbrow-windows-amd64.exe`  | Windows 10/11 x86-64  |
| `SHA256SUMS.txt`               | Checksums             |

On Linux, make the binary executable first: `chmod +x lightbrow-linux-amd64`.

## Web engine

lightbrow uses the web engine provided by the operating system:

| OS      | Engine          | Requirement                                                  |
|---------|-----------------|--------------------------------------------------------------|
| Linux   | WebKitGTK 4.1   | `sudo apt install libwebkit2gtk-4.1-0` (usually preinstalled) |
| Windows | WebView2 (Edge) | Preinstalled on Windows 10/11                                |

The `libwebview` native library is embedded in the binary, which has no other dependency.

## Build

No cgo: both targets build from Linux.

```bash
go build -o lightbrow .
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" -o lightbrow.exe .
```

## Release

The `.github/workflows/release.yml` workflow builds both binaries and publishes a GitHub release when a version tag is pushed:

```bash
git tag v1.0.0
git push origin v1.0.0
```

It can also be started manually from the Actions tab: binaries are then available as workflow artifacts, without creating a release.

## Files

- `main.go`: entry point, URL handling, toolbar actions (shared by both OSes)
- `browser_linux.go`: full-screen GTK window, native GTK toolbar above the WebKit view
- `browser_windows.go`: full-screen Win32 window, native Windows buttons, WebView2 embedded below the toolbar
