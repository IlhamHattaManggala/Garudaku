//go:build windows

package stdlib

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/jchv/go-webview2"
)

// launchNativeWindow membuka jendela desktop native menggunakan WebView2 di Windows.
// Jika WebView2 tidak tersedia atau GARUDAKU_UI_MODE=web, fallback ke Edge App Mode / browser.
func launchNativeWindow(judul string, lebar, tinggi int, url string) {
	mode := os.Getenv("GARUDAKU_UI_MODE")
	if mode == "headless" {
		return
	}
	if mode != "web" {
		w := webview2.NewWithOptions(webview2.WebViewOptions{
			Debug:     false,
			AutoFocus: true,
			WindowOptions: webview2.WindowOptions{
				Title:  judul,
				Width:  uint(lebar),
				Height: uint(tinggi),
				Center: true,
			},
		})
		if w != nil {
			defer w.Destroy()
			w.Navigate(url)
			w.Run()
			return
		}
	}

	appCmd := exec.Command("cmd", "/c", "start", "msedge", fmt.Sprintf("--app=%s", url), fmt.Sprintf("--window-size=%d,%d", lebar, tinggi))
	if err := appCmd.Start(); err != nil {
		_ = exec.Command("cmd", "/c", "start", url).Start()
	}
}
