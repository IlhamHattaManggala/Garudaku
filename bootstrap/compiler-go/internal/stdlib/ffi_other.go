//go:build !windows

package stdlib

import (
	"fmt"
	"os"
	"runtime"
)

func registerFFIPlatform(m *Module) {
	m.Members["muat"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return int64(0), fmt.Errorf("ffi.muat pada arsitektur ini belum didukung secara langsung tanpa dynamic linker")
	})

	m.Members["bebas"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return true, nil
	})

	m.Members["panggil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return int64(0), fmt.Errorf("ffi.panggil pada platform ini belum didukung")
	})

	m.Members["kotak_pesan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("ffi.kotak_pesan membutuhkan 2 argumen: judul dan pesan")
		}
		judul := fmt.Sprint(args[0])
		pesan := fmt.Sprint(args[1])
		fmt.Printf("\n[KOTAK PESAN: %s]\n%s\n\n", judul, pesan)
		return int64(1), nil
	})

	m.Members["suara_bip"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		fmt.Print("\a")
		return true, nil
	})

	m.Members["pid"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return int64(os.Getpid()), nil
	})

	m.Members["memori"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)

		hasil := map[string]interface{}{
			"alokasi_kb":       int64(ms.Alloc / 1024),
			"total_alokasi_kb": int64(ms.TotalAlloc / 1024),
			"sistem_kb":        int64(ms.Sys / 1024),
			"jumlah_gc":        int64(ms.NumGC),
			"goroutine":        int64(runtime.NumGoroutine()),
		}
		return hasil, nil
	})

	m.Members["arsitektur"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOARCH, nil
	})

	m.Members["sistem_operasi"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOOS, nil
	})
}

