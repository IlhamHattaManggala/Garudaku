//go:build !windows

package main

// initConsoleOutput pada platform non-Windows (Linux/macOS/BSD) tidak memerlukan pengaturan khusus
// karena emulator terminal Unix secara bawaan sudah memproses ANSI escape sequence.
func initConsoleOutput() {}
