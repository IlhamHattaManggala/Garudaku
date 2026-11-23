package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// WatchAndRun memantau perubahan berkas kode dan otomatis me-restart peladen aplikasi.
func WatchAndRun(entryFile string, cliArgs []string) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("gagal menemukan lokasi binary garudaku: %w", err)
	}

	fmt.Println("================================================================================")
	fmt.Println("GARUDAKU MODE PANTAU AKTIF (LIVE RELOAD)")
	fmt.Println("================================================================================")
	fmt.Printf("Titik Masuk : %s\n", entryFile)
	fmt.Println("Memantau    : sumber/, publik/, migrasi/, bibit/, paket.json, .env")
	fmt.Println("Tekan Ctrl+C untuk menghentikan pemantauan.")
	fmt.Println("================================================================================")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	var childCmd *exec.Cmd

	startChild := func() (*exec.Cmd, error) {
		args := append([]string{"run", entryFile}, cliArgs...)
		cmd := exec.Command(exePath, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, nil
	}

	stopChild := func(cmd *exec.Cmd) {
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}

	childCmd, err = startChild()
	if err != nil {
		return fmt.Errorf("gagal memulai aplikasi: %w", err)
	}
	defer stopChild(childCmd)

	go func() {
		<-sigChan
		fmt.Println("\n[PANTAU] Menghentikan peladen dan keluar dari mode pantau...")
		stopChild(childCmd)
		os.Exit(0)
	}()

	snapshot := takeDirectorySnapshot()

	for {
		time.Sleep(400 * time.Millisecond)

		current := takeDirectorySnapshot()
		changedFile := detectChange(snapshot, current)

		if changedFile != "" {
			fmt.Printf("\n[PANTAU] Perubahan terdeteksi pada '%s'. Memuat ulang peladen...\n", changedFile)
			stopChild(childCmd)
			time.Sleep(200 * time.Millisecond)

			childCmd, err = startChild()
			if err != nil {
				fmt.Printf("[PANTAU ERROR] Gagal memulai ulang aplikasi: %v\n", err)
			}
			snapshot = current
		}
	}
}

func takeDirectorySnapshot() map[string]int64 {
	snap := make(map[string]int64)

	dirsToWatch := []string{"sumber", "publik", "migrasi", "bibit"}
	filesToWatch := []string{"paket.json", ".env"}

	for _, f := range filesToWatch {
		if fi, err := os.Stat(f); err == nil {
			snap[f] = fi.ModTime().UnixNano()
		}
	}

	for _, d := range dirsToWatch {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			_ = filepath.Walk(d, func(path string, info os.FileInfo, err error) error {
				if err == nil && !info.IsDir() {
					snap[path] = info.ModTime().UnixNano()
				}
				return nil
			})
		}
	}

	return snap
}

func detectChange(oldSnap, newSnap map[string]int64) string {
	for path, newTime := range newSnap {
		if oldTime, exists := oldSnap[path]; !exists || oldTime != newTime {
			return path
		}
	}
	for path := range oldSnap {
		if _, exists := newSnap[path]; !exists {
			return path + " (dihapus)"
		}
	}
	return ""
}
