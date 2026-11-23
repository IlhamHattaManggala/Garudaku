//go:build windows

package stdlib

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

func registerFFIPlatform(m *Module) {
	// ffi.muat(nama_pustaka) -> Handle (Bilangan)
	m.Members["muat"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return int64(0), fmt.Errorf("ffi.muat membutuhkan nama pustaka dinamis (.dll)")
		}
		libName := fmt.Sprint(args[0])
		handle, err := syscall.LoadLibrary(libName)
		if err != nil {
			return int64(0), fmt.Errorf("gagal memuat pustaka dinamis '%s': %v", libName, err)
		}
		return int64(handle), nil
	})

	// ffi.bebas(handle) -> Logika
	m.Members["bebas"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 1 {
			return false, fmt.Errorf("ffi.bebas membutuhkan 1 argumen handle pustaka")
		}
		h := syscall.Handle(toInt(args[0]))
		err := syscall.FreeLibrary(h)
		if err != nil {
			return false, err
		}
		return true, nil
	})

	// ffi.panggil(handle, nama_fungsi, daftar_argumen) -> Bilangan
	m.Members["panggil"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("ffi.panggil membutuhkan minimal 2 argumen: handle dan nama fungsi")
		}
		h := syscall.Handle(toInt(args[0]))
		procName := fmt.Sprint(args[1])
		proc, err := syscall.GetProcAddress(h, procName)
		if err != nil {
			return int64(0), fmt.Errorf("fungsi '%s' tidak ditemukan dalam pustaka: %v", procName, err)
		}

		var callArgs []uintptr
		if len(args) >= 3 {
			sliceArgs := toSlice(args[2])
			for _, arg := range sliceArgs {
				switch v := arg.(type) {
				case int64:
					callArgs = append(callArgs, uintptr(v))
				case int:
					callArgs = append(callArgs, uintptr(v))
				case float64:
					callArgs = append(callArgs, uintptr(int64(v)))
				case bool:
					if v {
						callArgs = append(callArgs, uintptr(1))
					} else {
						callArgs = append(callArgs, uintptr(0))
					}
				case string:
					ptr, err := syscall.UTF16PtrFromString(v)
					if err == nil {
						callArgs = append(callArgs, uintptr(unsafe.Pointer(ptr)))
					} else {
						callArgs = append(callArgs, uintptr(0))
					}
				default:
					callArgs = append(callArgs, uintptr(0))
				}
			}
		}

		r1, _, _ := syscall.SyscallN(proc, callArgs...)
		return int64(r1), nil
	})

	// ffi.kotak_pesan(judul, pesan) -> Bilangan (ID tombol yang ditekan)
	m.Members["kotak_pesan"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		if len(args) < 2 {
			return int64(0), fmt.Errorf("ffi.kotak_pesan membutuhkan 2 argumen: judul dan pesan")
		}
		judul := fmt.Sprint(args[0])
		pesan := fmt.Sprint(args[1])

		user32, err := syscall.LoadLibrary("user32.dll")
		if err != nil {
			return int64(0), fmt.Errorf("gagal memuat user32.dll: %v", err)
		}
		defer syscall.FreeLibrary(user32)

		msgBox, err := syscall.GetProcAddress(user32, "MessageBoxW")
		if err != nil {
			return int64(0), err
		}

		pText, _ := syscall.UTF16PtrFromString(pesan)
		pCaption, _ := syscall.UTF16PtrFromString(judul)

		// MessageBoxW(0, text, caption, MB_OK | MB_ICONINFORMATION)
		ret, _, _ := syscall.SyscallN(msgBox, 0, uintptr(unsafe.Pointer(pText)), uintptr(unsafe.Pointer(pCaption)), 0x00000040)
		return int64(ret), nil
	})

	// ffi.suara_bip(frekuensi, durasi_ms) -> Logika
	m.Members["suara_bip"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		freq := uint32(800)
		dur := uint32(200)
		if len(args) >= 1 {
			freq = uint32(toInt(args[0]))
		}
		if len(args) >= 2 {
			dur = uint32(toInt(args[1]))
		}

		kernel32, err := syscall.LoadLibrary("kernel32.dll")
		if err != nil {
			return false, err
		}
		defer syscall.FreeLibrary(kernel32)

		beepProc, err := syscall.GetProcAddress(kernel32, "Beep")
		if err != nil {
			return false, err
		}

		ret, _, _ := syscall.SyscallN(beepProc, uintptr(freq), uintptr(dur))
		return ret != 0, nil
	})

	// ffi.pid() -> Bilangan
	m.Members["pid"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return int64(os.Getpid()), nil
	})

	// ffi.memori() -> Peta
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

	// ffi.arsitektur() -> Teks
	m.Members["arsitektur"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOARCH, nil
	})

	// ffi.sistem_operasi() -> Teks
	m.Members["sistem_operasi"] = BuiltinFunction(func(args []interface{}) (interface{}, error) {
		return runtime.GOOS, nil
	})
}
