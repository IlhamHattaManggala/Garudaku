//go:build !windows

package stdlib

import (
	"os"
	"os/exec"
	"runtime"
)

func launchNativeWindow(judul string, lebar, tinggi int, url string) {
	if os.Getenv("GARUDAKU_UI_MODE") == "headless" {
		return
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("open", url).Start()
		return
	}
	_ = exec.Command("xdg-open", url).Start()
}
