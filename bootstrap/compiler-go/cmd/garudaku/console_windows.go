//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// initConsoleOutput mengaktifkan dukungan pemrosesan ANSI escape code pada konsol Windows (cmd.exe / PowerShell).
func initConsoleOutput() {
	stdout := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(stdout, &mode); err == nil {
		_ = windows.SetConsoleMode(stdout, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	}
}
