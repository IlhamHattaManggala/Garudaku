package main

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows/registry"
)

// ============================================================================
// PEMASANG RESMI BAHASA PEMROGRAMAN GARUDAKU (MODERN DEVELOPER GUI INSTALLER)
// Antarmuka: Microsoft Edge WebView2 (Blink/Chromium Hardware Accelerated)
// Desain: Gold + Obsidian Midnight — Wide Landscape Developer Studio Layout
// ============================================================================

//go:embed payload/bin/garudaku.exe
var binGarudaku []byte

//go:embed payload/garudaku.png
var logoPNG []byte

//go:embed payload/garudaku-vscode-1.0.0.vsix
var vsixData []byte

//go:embed payload/pustaka/*.gku
var pustakaFS embed.FS

//go:embed payload/runtime/android-arm64/libgarudaku.so
var androidRuntimeSO []byte

const (
	AppVersion = "1.0.0"

	WindowWidth  = 860
	WindowHeight = 550

	BIF_RETURNONLYFSDIRS = 0x00000001
	BIF_NEWDIALOGSTYLE   = 0x00000040
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modShell32  = syscall.NewLazyDLL("shell32.dll")
	modOle32    = syscall.NewLazyDLL("ole32.dll")
	modDwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	modGdi32    = syscall.NewLazyDLL("gdi32.dll")

	procSendMessageW          = modUser32.NewProc("SendMessageW")
	procCreateIconIndirect    = modUser32.NewProc("CreateIconIndirect")
	procCreateDIBSection      = modGdi32.NewProc("CreateDIBSection")
	procDeleteObject          = modGdi32.NewProc("DeleteObject")
	procSHBrowseForFolderW    = modShell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW  = modShell32.NewProc("SHGetPathFromIDListW")
	procCoTaskMemFree         = modOle32.NewProc("CoTaskMemFree")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")
	procSendMessageTimeoutW   = modUser32.NewProc("SendMessageTimeoutW")
)

type BROWSEINFOW struct {
	HwndOwner      uintptr
	PidlRoot       uintptr
	PszDisplayName *uint16
	LpszTitle      *uint16
	UlFlags        uint32
	Lpfn           uintptr
	LParam         uintptr
	IImage         int32
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	Header BITMAPINFOHEADER
	Colors [1]uint32
}

type ICONINFO struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

func main() {
	// Mode Pencopot Pemasangan CLI (-u / --uninstall / copot)
	if len(os.Args) >= 2 && (os.Args[1] == "-u" || os.Args[1] == "--uninstall" || os.Args[1] == "copot") {
		targetDir := getDefaultInstallDir()
		binDir := filepath.Join(targetDir, "bin")
		runUninstall(targetDir, binDir)
		return
	}

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug: false,
		WindowOptions: webview2.WindowOptions{
			Title:  "Pemasang Garudaku",
			Width:  WindowWidth,
			Height: WindowHeight,
			Center: true,
		},
	})
	if w == nil {
		fmt.Println("Gagal menginisialisasi antarmuka WebView2. Pastikan Microsoft Edge Runtime terpasang.")
		return
	}
	defer w.Destroy()

	hwnd := uintptr(w.Window())

	// 1. Aktifkan Immersive Dark Mode Titlebar pada Windows 10/11
	val := int32(1)
	procDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&val)), 4)
	procDwmSetWindowAttribute.Call(hwnd, 19, uintptr(unsafe.Pointer(&val)), 4)

	// 2. Pasang Ikon Emas Garudaku pada Titlebar & Taskbar
	if len(logoPNG) > 0 {
		hBmp := createBitmapFromPNG(logoPNG, 64, 64)
		if hBmp != 0 {
			var ii ICONINFO
			ii.FIcon = 1
			ii.HbmColor = hBmp
			ii.HbmMask = hBmp
			hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
			if hIcon != 0 {
				procSendMessageW.Call(hwnd, 0x0080, 1, hIcon) // ICON_BIG
				procSendMessageW.Call(hwnd, 0x0080, 0, hIcon) // ICON_SMALL
			}
			procDeleteObject.Call(hBmp)
		}
	}

	// 3. Kunci Ukuran Jendela Horizontal Lebar Modern (860 x 550)
	w.SetSize(WindowWidth, WindowHeight, webview2.HintFixed)

	// 4. Hubungkan Fungsi Go ke JavaScript
	w.Bind("getDefaultDir", func() (string, error) {
		return getDefaultInstallDir(), nil
	})

	w.Bind("browseFolder", func() (string, error) {
		return browseForFolder(hwnd), nil
	})

	w.Bind("startInstall", func(targetDir string, optPath, optAssoc, optShortcut, optEditor bool) error {
		go runInstallation(w, targetDir, optPath, optAssoc, optShortcut, optEditor)
		return nil
	})

	w.Bind("openTerminal", func(targetDir string) error {
		exePath := filepath.Join(targetDir, "bin", "garudaku.exe")
		_ = exec.Command("cmd.exe", "/K", fmt.Sprintf(`"%s" repl`, exePath)).Start()
		w.Terminate()
		return nil
	})

	w.Bind("openFolder", func(targetDir string) error {
		_ = exec.Command("explorer.exe", targetDir).Start()
		return nil
	})

	w.Bind("exitApp", func() error {
		w.Terminate()
		return nil
	})

	// 5. Render Antarmuka Modern HTML/CSS/JS (Landscape Studio Layout)
	htmlContent := generateHTML()
	w.SetHtml(htmlContent)

	// 6. Jalankan Siklus Utama
	w.Run()
}

func browseForFolder(hwnd uintptr) string {
	titlePtr, _ := syscall.UTF16PtrFromString("Pilih Folder Tujuan Instalasi Garudaku")
	var bi BROWSEINFOW
	bi.HwndOwner = hwnd
	bi.LpszTitle = titlePtr
	bi.UlFlags = BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE

	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl != 0 {
		var pathBuf [1024]uint16
		procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
		procCoTaskMemFree.Call(pidl)

		chosenPath := syscall.UTF16ToString(pathBuf[:])
		if strings.TrimSpace(chosenPath) != "" {
			return filepath.Join(chosenPath, "Garudaku")
		}
	}
	return ""
}

func runInstallation(w webview2.WebView, targetDir string, optPath, optAssoc, optShortcut, optEditor bool) {
	sendProgress := func(pct int, status, logLine string) {
		w.Dispatch(func() {
			js := fmt.Sprintf("window.onInstallProgress(%d, %q, %q);", pct, status, logLine)
			w.Eval(js)
		})
	}

	sendProgress(5, "Menyiapkan direktori instalasi...", "[1/7] Menyiapkan direktori sistem Garudaku...")
	binDir := filepath.Join(targetDir, "bin")
	pustakaDir := filepath.Join(targetDir, "pustaka")
	_ = os.MkdirAll(binDir, 0755)
	_ = os.MkdirAll(pustakaDir, 0755)

	sendProgress(20, "Mengekstrak biner utama garudaku.exe...", "[2/7] Mengekstrak biner garudaku.exe (Native 64-bit)...")
	dstExe := filepath.Join(binDir, "garudaku.exe")
	rootExe := filepath.Join(targetDir, "garudaku.exe")
	if len(binGarudaku) > 0 {
		_ = os.WriteFile(dstExe, binGarudaku, 0755)
		_ = os.WriteFile(rootExe, binGarudaku, 0755)
	}

	sendProgress(40, "Mengekstrak pustaka standar resmi...", "[3/7] Memasang modul pustaka standar resmi (*.gku)...")
	entries, err := pustakaFS.ReadDir("payload/pustaka")
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".gku") {
				content, err := pustakaFS.ReadFile("payload/pustaka/" + e.Name())
				if err == nil {
					_ = os.WriteFile(filepath.Join(pustakaDir, e.Name()), content, 0644)
				}
			}
		}
	}

	if len(logoPNG) > 0 {
		_ = os.WriteFile(filepath.Join(targetDir, "garudaku.png"), logoPNG, 0644)
	}

	if len(androidRuntimeSO) > 0 {
		rtDir := filepath.Join(targetDir, "runtime", "android-arm64")
		_ = os.MkdirAll(rtDir, 0755)
		_ = os.WriteFile(filepath.Join(rtDir, "libgarudaku.so"), androidRuntimeSO, 0755)
	}

	if optPath {
		sendProgress(55, "Mendaftarkan ke variabel lingkungan PATH...", "[4/7] Mendaftarkan direktori biner ke variabel PATH Windows...")
		addPathToEnvironment(binDir, targetDir)
	} else {
		sendProgress(55, "Melewati penambahan PATH...", "[4/7] Penambahan PATH dilewati.")
	}

	if optAssoc {
		sendProgress(70, "Mendaftarkan asosiasi berkas .gku...", "[5/7] Mengasosiasikan ekstensi .gku dengan Garudaku di Windows Explorer...")
		registerFileAssociation(dstExe)
	} else {
		sendProgress(70, "Melewati asosiasi berkas...", "[5/7] Asosiasi ekstensi .gku dilewati.")
	}

	if optShortcut {
		sendProgress(80, "Membuat pintasan Terminal di Desktop...", "[6/7] Membuat pintasan Garudaku REPL di Desktop...")
		createDesktopShortcut(dstExe)
	} else {
		sendProgress(80, "Melewati pintasan desktop...", "[6/7] Pintasan Desktop dilewati.")
	}

	if optEditor {
		sendProgress(90, "Memasang ekstensi editor resmi...", "[7/7] Memasang ekstensi Garudaku untuk VS Code / Editor modern...")
		installEditorExtension(targetDir)
	} else {
		sendProgress(90, "Melewati ekstensi editor...", "[7/7] Pemasangan ekstensi editor dilewati.")
	}

	createUninstallerScript(targetDir, binDir)

	sendProgress(100, "Instalasi selesai dan siap digunakan!", "[SUKSES] Seluruh ekosistem Garudaku berhasil terpasang secara mandiri.")

	w.Dispatch(func() {
		w.Eval("window.onInstallCompleted();")
	})
}

func runSilentCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	return cmd.Run()
}

func cleanObsoleteExtension(extensionsDir string, extIdPrefix string) {
	obsoleteFile := filepath.Join(extensionsDir, ".obsolete")
	data, err := os.ReadFile(obsoleteFile)
	if err != nil {
		return
	}
	var obs map[string]interface{}
	if err := json.Unmarshal(data, &obs); err != nil {
		return
	}
	modified := false
	for k := range obs {
		if strings.HasPrefix(strings.ToLower(k), strings.ToLower(extIdPrefix)) {
			delete(obs, k)
			modified = true
		}
	}
	if modified {
		if updated, err := json.Marshal(obs); err == nil {
			_ = os.WriteFile(obsoleteFile, updated, 0644)
		}
	}
}

func installEditorExtension(targetDir string) {
	if len(vsixData) == 0 {
		return
	}
	extDir := filepath.Join(targetDir, "ekstensi")
	_ = os.MkdirAll(extDir, 0755)
	vsixPath := filepath.Join(extDir, "garudaku-vscode-1.0.0.vsix")
	_ = os.WriteFile(vsixPath, vsixData, 0644)

	userProfile := os.Getenv("USERPROFILE")
	if userProfile != "" {
		dirs := []string{
			filepath.Join(userProfile, ".antigravity", "extensions"),
			filepath.Join(userProfile, ".antigravity-ide", "extensions"),
			filepath.Join(userProfile, ".vscode", "extensions"),
			filepath.Join(userProfile, ".cursor", "extensions"),
			filepath.Join(userProfile, ".vscode-oss", "extensions"),
		}
		for _, d := range dirs {
			cleanObsoleteExtension(d, "garudaku.garudaku-vscode")
			targetExt := filepath.Join(d, "garudaku.garudaku-vscode-1.0.0")
			_ = unzipExtension(vsixData, targetExt)
			cleanObsoleteExtension(d, "garudaku.garudaku-vscode")
		}
	}

	// 5. Eksekusi CLI instalasi resmi secara senyap (tanpa memunculkan jendela terminal)
	go func() {
		localAppData := os.Getenv("LOCALAPPDATA")
		progFiles := os.Getenv("ProgramFiles")

		runEditorCmd := func(cliPath string, args string) {
			if _, err := os.Stat(cliPath); err == nil {
				_ = runSilentCommand("cmd.exe", "/c", fmt.Sprintf(`"%s" %s`, cliPath, args))
			}
		}

		args := fmt.Sprintf(`--install-extension "%s" --force`, vsixPath)

		// Antigravity IDE
		if localAppData != "" {
			runEditorCmd(filepath.Join(localAppData, "Programs", "Antigravity IDE", "bin", "antigravity-ide.cmd"), args)
		}
		_ = runSilentCommand("cmd.exe", "/c", "antigravity-ide "+args)

		// VS Code
		if localAppData != "" {
			runEditorCmd(filepath.Join(localAppData, "Programs", "Microsoft VS Code", "bin", "code.cmd"), args)
		}
		if progFiles != "" {
			runEditorCmd(filepath.Join(progFiles, "Microsoft VS Code", "bin", "code.cmd"), args)
		}
		_ = runSilentCommand("cmd.exe", "/c", "code "+args)

		// Cursor
		if localAppData != "" {
			runEditorCmd(filepath.Join(localAppData, "Programs", "Cursor", "bin", "cursor.cmd"), args)
		}
		_ = runSilentCommand("cmd.exe", "/c", "cursor "+args)

		// VSCodium
		if localAppData != "" {
			runEditorCmd(filepath.Join(localAppData, "Programs", "VSCodium", "bin", "codium.cmd"), args)
		}
		_ = runSilentCommand("cmd.exe", "/c", "codium "+args)
	}()
}

func unzipExtension(data []byte, destDir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	_ = os.MkdirAll(destDir, 0755)
	for _, f := range r.File {
		if f.Name == "extension.vsixmanifest" {
			targetPath := filepath.Join(destDir, ".vsixmanifest")
			rc, err := f.Open()
			if err == nil {
				buf, _ := io.ReadAll(rc)
				rc.Close()
				_ = os.WriteFile(targetPath, buf, 0644)
			}
			continue
		}
		if !strings.HasPrefix(f.Name, "extension/") {
			continue
		}
		relPath := strings.TrimPrefix(f.Name, "extension/")
		if relPath == "" {
			continue
		}
		targetPath := filepath.Join(destDir, relPath)
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(targetPath, 0755)
			continue
		}
		_ = os.MkdirAll(filepath.Dir(targetPath), 0755)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		buf, err := io.ReadAll(rc)
		rc.Close()
		if err == nil {
			_ = os.WriteFile(targetPath, buf, 0644)
		}
	}
	return nil
}

func getDefaultInstallDir() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = os.Getenv("USERPROFILE")
	}
	return filepath.Join(localAppData, "Garudaku")
}

func addPathToEnvironment(paths ...string) {
	// 1. Tambah ke User PATH (HKCU\Environment) secara langsung via Windows Registry API (tanpa memunculkan terminal)
	if key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.ALL_ACCESS); err == nil {
		currentPath, _, _ := key.GetStringValue("Path")
		parts := strings.Split(currentPath, ";")
		modified := false
		for _, p := range paths {
			if strings.TrimSpace(p) == "" {
				continue
			}
			found := false
			for _, part := range parts {
				if strings.EqualFold(strings.TrimSpace(part), strings.TrimSpace(p)) {
					found = true
					break
				}
			}
			if !found {
				parts = append(parts, p)
				modified = true
			}
		}
		if modified {
			newPath := strings.Join(parts, ";")
			_ = key.SetStringValue("Path", newPath)
		}
		key.Close()
	}

	// 2. Tambah ke System PATH (HKLM) secara langsung jika memiliki hak Administrator
	if mKey, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.ALL_ACCESS); err == nil {
		currentPath, _, _ := mKey.GetStringValue("Path")
		parts := strings.Split(currentPath, ";")
		modified := false
		for _, p := range paths {
			if strings.TrimSpace(p) == "" {
				continue
			}
			found := false
			for _, part := range parts {
				if strings.EqualFold(strings.TrimSpace(part), strings.TrimSpace(p)) {
					found = true
					break
				}
			}
			if !found {
				parts = append(parts, p)
				modified = true
			}
		}
		if modified {
			newPath := strings.Join(parts, ";")
			_ = mKey.SetStringValue("Path", newPath)
		}
		mKey.Close()
	}

	// 3. Broadcast Win32 WM_SETTINGCHANGE
	envStr, _ := syscall.UTF16PtrFromString("Environment")
	var result uintptr
	procSendMessageTimeoutW.Call(
		0xFFFF, 0x001A, 0,
		uintptr(unsafe.Pointer(envStr)),
		2, 5000,
		uintptr(unsafe.Pointer(&result)),
	)
}

func registerFileAssociation(exePath string) {
	// Registrasi ekstensi .gku secara langsung via Windows Registry API murni tanpa terminal
	if k1, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\.gku`, registry.ALL_ACCESS); err == nil {
		_ = k1.SetStringValue("", "Garudaku.SourceFile")
		k1.Close()
	}

	if k2, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile`, registry.ALL_ACCESS); err == nil {
		_ = k2.SetStringValue("", "Berkas Kode Sumber Garudaku")
		k2.Close()
	}

	if k3, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile\shell\open\command`, registry.ALL_ACCESS); err == nil {
		cmdStr := fmt.Sprintf(`"%s" run "%%1"`, exePath)
		_ = k3.SetStringValue("", cmdStr)
		k3.Close()
	}
}

func createDesktopShortcut(exePath string) {
	desktop := filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	shortcutPath := filepath.Join(desktop, "Garudaku REPL.lnk")
	script := fmt.Sprintf(`$ws = New-Object -ComObject WScript.Shell; $s = $ws.CreateShortcut('%s'); $s.TargetPath = 'cmd.exe'; $s.Arguments = '/K "%s" repl'; $s.Description = 'Garudaku Programming Language REPL'; $s.Save()`, shortcutPath, exePath)
	_ = runSilentCommand("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
}

func createUninstallerScript(targetDir, binDir string) {
	uninstBat := filepath.Join(targetDir, "copot_pemasangan.bat")
	content := fmt.Sprintf(`@echo off
title Pencopot Pemasangan Garudaku
echo ============================================================
echo PENGHAPUSAN INSTALASI BAHASA PEMROGRAMAN GARUDAKU
echo ============================================================
echo.
echo Menghapus direktori dari PATH Lingkungan Windows...
powershell -NoProfile -Command "$p = [Environment]::GetEnvironmentVariable('Path', 'User'); $np = ($p.Split(';') | Where-Object { $_ -ne '%s' }) -join ';'; [Environment]::SetEnvironmentVariable('Path', $np, 'User')"
echo Menghapus asosiasi berkas .gku...
reg delete HKCU\Software\Classes\Garudaku.SourceFile /f >nul 2>&1
reg delete HKCU\Software\Classes\.gku /f >nul 2>&1
echo Menghapus pintasan desktop...
del "%%USERPROFILE%%\Desktop\Garudaku REPL.lnk" >nul 2>&1
echo Menghapus ekstensi editor...
powershell -NoProfile -Command "if (Test-Path '$env:USERPROFILE\.vscode\extensions\garudaku.garudaku-vscode-1.0.0') { Remove-Item -Recurse -Force '$env:USERPROFILE\.vscode\extensions\garudaku.garudaku-vscode-1.0.0' }"
echo.
echo Garudaku berhasil dicopot dari sistem Anda.
echo Menghapus direktori program: %s
cd /d %%TEMP%%
rd /s /q "%s"
echo Selesai.
pause
`, binDir, targetDir, targetDir)
	_ = os.WriteFile(uninstBat, []byte(content), 0644)
}

func runUninstall(targetDir, binDir string) {
	fmt.Println("Mencopot pemasangan Garudaku...")
	// Hapus dari User PATH via Registry API
	if key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.ALL_ACCESS); err == nil {
		currentPath, _, _ := key.GetStringValue("Path")
		parts := strings.Split(currentPath, ";")
		var newParts []string
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" && !strings.EqualFold(trimmed, binDir) && !strings.EqualFold(trimmed, targetDir) {
				newParts = append(newParts, trimmed)
			}
		}
		_ = key.SetStringValue("Path", strings.Join(newParts, ";"))
		key.Close()
	}

	// Hapus dari Machine PATH jika elevated
	if mKey, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, registry.ALL_ACCESS); err == nil {
		currentPath, _, _ := mKey.GetStringValue("Path")
		parts := strings.Split(currentPath, ";")
		var newParts []string
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" && !strings.EqualFold(trimmed, binDir) && !strings.EqualFold(trimmed, targetDir) {
				newParts = append(newParts, trimmed)
			}
		}
		_ = mKey.SetStringValue("Path", strings.Join(newParts, ";"))
		mKey.Close()
	}

	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile\shell\open\command`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile\shell\open`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile\shell`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\Garudaku.SourceFile`)
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Classes\.gku`)

	desktopLnk := filepath.Join(os.Getenv("USERPROFILE"), "Desktop", "Garudaku REPL.lnk")
	_ = os.Remove(desktopLnk)

	// Hapus ekstensi dari semua editor
	userProfile := os.Getenv("USERPROFILE")
	if userProfile != "" {
		_ = os.RemoveAll(filepath.Join(userProfile, ".antigravity", "extensions", "garudaku.garudaku-vscode-1.0.0"))
		_ = os.RemoveAll(filepath.Join(userProfile, ".antigravity-ide", "extensions", "garudaku.garudaku-vscode-1.0.0"))
		_ = os.RemoveAll(filepath.Join(userProfile, ".vscode", "extensions", "garudaku.garudaku-vscode-1.0.0"))
		_ = os.RemoveAll(filepath.Join(userProfile, ".cursor", "extensions", "garudaku.garudaku-vscode-1.0.0"))
		_ = os.RemoveAll(filepath.Join(userProfile, ".vscode-oss", "extensions", "garudaku.garudaku-vscode-1.0.0"))
	}
	_ = os.RemoveAll(targetDir)
	fmt.Println("Pencopotan Garudaku selesai dengan sukses.")
}

func createBitmapFromPNG(data []byte, targetW, targetH int) uintptr {
	srcImg, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	srcBounds := srcImg.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	var bi BITMAPINFO
	bi.Header.BiSize = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.BiWidth = int32(targetW)
	bi.Header.BiHeight = -int32(targetH)
	bi.Header.BiPlanes = 1
	bi.Header.BiBitCount = 32
	bi.Header.BiCompression = 0

	var bits unsafe.Pointer
	hBitmap, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bi)),
		0,
		uintptr(unsafe.Pointer(&bits)),
		0, 0,
	)
	if hBitmap == 0 || bits == nil {
		return 0
	}
	buf := (*[1 << 24]byte)(bits)[: targetW*targetH*4 : targetW*targetH*4]
	for dy := 0; dy < targetH; dy++ {
		sy := float64(dy) * float64(srcH) / float64(targetH)
		for dx := 0; dx < targetW; dx++ {
			sx := float64(dx) * float64(srcW) / float64(targetW)
			r, g, b, a := sampleBilinear(srcImg, sx, sy, srcW, srcH)
			blendR := byte((int(r)*int(a) + 9*(255-int(a))) / 255)
			blendG := byte((int(g)*int(a) + 13*(255-int(a))) / 255)
			blendB := byte((int(b)*int(a) + 22*(255-int(a))) / 255)
			offset := (dy*targetW + dx) * 4
			buf[offset+0] = blendB
			buf[offset+1] = blendG
			buf[offset+2] = blendR
			buf[offset+3] = 0
		}
	}
	return hBitmap
}

func sampleBilinear(src image.Image, x, y float64, w, h int) (byte, byte, byte, byte) {
	x0 := int(x)
	y0 := int(y)
	x1 := x0 + 1
	if x1 >= w {
		x1 = w - 1
	}
	y1 := y0 + 1
	if y1 >= h {
		y1 = h - 1
	}
	fx := x - float64(x0)
	fy := y - float64(y0)
	c00r, c00g, c00b, c00a := src.At(x0, y0).RGBA()
	c10r, c10g, c10b, c10a := src.At(x1, y0).RGBA()
	c01r, c01g, c01b, c01a := src.At(x0, y1).RGBA()
	c11r, c11g, c11b, c11a := src.At(x1, y1).RGBA()
	interp := func(v00, v10, v01, v11 uint32) byte {
		top := float64(v00>>8)*(1-fx) + float64(v10>>8)*fx
		bot := float64(v01>>8)*(1-fx) + float64(v11>>8)*fx
		val := top*(1-fy) + bot*fy
		if val > 255 {
			return 255
		}
		if val < 0 {
			return 0
		}
		return byte(val)
	}
	return interp(c00r, c10r, c01r, c11r),
		interp(c00g, c10g, c01g, c11g),
		interp(c00b, c10b, c01b, c11b),
		interp(c00a, c10a, c01a, c11a)
}

func generateHTML() string {
	b64Logo := base64.StdEncoding.EncodeToString(logoPNG)

	tpl := `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pemasang Garudaku</title>
  <style>
    :root {
      --bg-base: #0A0E17;
      --bg-surface: #101625;
      --bg-surface-hover: #161F33;
      --border-subtle: rgba(255, 255, 255, 0.08);
      --border-active: rgba(245, 158, 11, 0.4);
      --gold-primary: #F59E0B;
      --gold-gradient: linear-gradient(135deg, #F59E0B 0%, #D97706 100%);
      --gold-glow: rgba(245, 158, 11, 0.28);
      --text-primary: #F8FAFC;
      --text-secondary: #94A3B8;
      --text-tertiary: #64748B;
      --emerald: #10B981;
    }

    * {
      box-sizing: border-box;
      margin: 0;
      padding: 0;
      -webkit-font-smoothing: antialiased;
      user-select: none;
    }

    body {
      background-color: var(--bg-base);
      color: var(--text-primary);
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI Variable", "Segoe UI", Roboto, "Inter", sans-serif;
      font-size: 13px;
      line-height: 1.5;
      height: 100vh;
      display: flex;
      flex-direction: column;
      overflow: hidden;
      cursor: default;
    }

    /* HEADER */
    .header {
      padding: 14px 28px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      border-bottom: 1px solid var(--border-subtle);
      background: linear-gradient(180deg, rgba(245, 158, 11, 0.05) 0%, transparent 100%);
      flex-shrink: 0;
    }

    .brand-wrap {
      display: flex;
      align-items: center;
      gap: 14px;
    }

    .brand-logo {
      width: 44px;
      height: 44px;
      object-fit: contain;
      filter: drop-shadow(0 4px 14px rgba(245, 158, 11, 0.32));
    }

    .brand-info {
      display: flex;
      flex-direction: column;
      gap: 2px;
    }

    .brand-title-row {
      display: flex;
      align-items: center;
      gap: 10px;
    }

    .brand-title {
      font-size: 19px;
      font-weight: 700;
      letter-spacing: -0.02em;
      color: var(--text-primary);
    }

    .brand-badge {
      font-size: 11px;
      font-weight: 600;
      font-family: "Cascadia Code", Consolas, monospace;
      color: var(--gold-primary);
      background: rgba(245, 158, 11, 0.12);
      border: 1px solid rgba(245, 158, 11, 0.25);
      padding: 1px 7px;
      border-radius: 999px;
    }

    .brand-desc {
      font-size: 11.5px;
      color: var(--text-secondary);
    }

    .header-tag {
      font-size: 11px;
      color: var(--text-tertiary);
      border: 1px solid var(--border-subtle);
      padding: 4px 10px;
      border-radius: 6px;
      background: rgba(255, 255, 255, 0.02);
      letter-spacing: 0.02em;
    }

    /* MAIN CONTAINER (2-COLUMN BALANCED WIDE GRID) */
    .main-grid {
      flex: 1;
      padding: 16px 28px;
      display: grid;
      grid-template-columns: 350px 1fr;
      gap: 24px;
      align-items: start;
      overflow: hidden;
    }

    .col-left {
      display: flex;
      flex-direction: column;
      gap: 14px;
    }

    .col-right {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }

    .section-title {
      font-size: 11px;
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: var(--gold-primary);
      margin-bottom: 6px;
    }

    /* DIRECTORY SELECTOR */
    .dir-group {
      display: flex;
      gap: 8px;
      background: var(--bg-surface);
      border: 1px solid var(--border-subtle);
      border-radius: 8px;
      padding: 4px 5px 4px 12px;
      align-items: center;
      transition: all 0.2s ease;
    }

    .dir-group:focus-within {
      border-color: var(--gold-primary);
      box-shadow: 0 0 0 2px rgba(245, 158, 11, 0.15);
    }

    .dir-input {
      flex: 1;
      background: transparent;
      border: none;
      outline: none;
      color: var(--text-primary);
      font-size: 12px;
      font-family: inherit;
      user-select: text;
    }

    .btn-browse {
      background: #1E293B;
      color: #E2E8F0;
      border: 1px solid rgba(255, 255, 255, 0.08);
      border-radius: 6px;
      padding: 6px 12px;
      font-size: 11.5px;
      font-weight: 500;
      cursor: pointer;
      transition: all 0.15s ease;
      white-space: nowrap;
    }

    .btn-browse:hover {
      background: #2D3D54;
      color: #FFFFFF;
    }

    .btn-browse:active {
      transform: scale(0.97);
    }

    /* PROGRESS & TERMINAL */
    .progress-section {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }

    .progress-status-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      font-size: 11.5px;
    }

    .progress-status {
      display: flex;
      align-items: center;
      gap: 7px;
      color: var(--text-secondary);
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
      max-width: 290px;
    }

    .status-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--gold-primary);
      flex-shrink: 0;
    }

    .status-dot.pulsing {
      animation: pulseDot 1.2s infinite;
    }

    .status-dot.success {
      background: var(--emerald);
      animation: none;
    }

    @keyframes pulseDot {
      0%, 100% { opacity: 1; transform: scale(1); }
      50% { opacity: 0.35; transform: scale(0.8); }
    }

    .progress-percent {
      font-family: "Cascadia Code", Consolas, monospace;
      font-size: 11.5px;
      font-weight: 600;
      color: var(--gold-primary);
    }

    .progress-track {
      width: 100%;
      height: 6px;
      background: #141A29;
      border-radius: 999px;
      overflow: hidden;
      position: relative;
    }

    .progress-fill {
      height: 100%;
      width: 0%;
      background: var(--gold-gradient);
      border-radius: 999px;
      transition: width 0.3s cubic-bezier(0.4, 0, 0.2, 1);
      box-shadow: 0 0 10px var(--gold-glow);
    }

    .progress-fill.success {
      background: var(--emerald);
      box-shadow: 0 0 12px rgba(16, 185, 129, 0.4);
    }

    .terminal-box {
      background: #06090F;
      border: 1px solid var(--border-subtle);
      border-radius: 8px;
      padding: 8px 12px;
      height: 142px;
      overflow-y: auto;
      font-family: "Cascadia Code", Consolas, monospace;
      font-size: 11px;
      color: var(--text-secondary);
      display: flex;
      flex-direction: column;
      gap: 3px;
      scroll-behavior: smooth;
    }

    .terminal-line {
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }

    .terminal-line.success {
      color: #34D399;
    }

    .terminal-line.accent {
      color: var(--gold-primary);
    }

    /* RIGHT COLUMN: 4 INTEGRATION OPTIONS */
    .options-group {
      background: var(--bg-surface);
      border: 1px solid var(--border-subtle);
      border-radius: 10px;
      overflow: hidden;
    }

    .option-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 10px 14px;
      cursor: pointer;
      transition: background-color 0.15s ease;
      border-bottom: 1px solid var(--border-subtle);
    }

    .option-row:last-child {
      border-bottom: none;
    }

    .option-row:hover {
      background-color: var(--bg-surface-hover);
    }

    .option-texts {
      display: flex;
      flex-direction: column;
      gap: 1.5px;
      padding-right: 14px;
    }

    .option-title {
      font-size: 12.5px;
      font-weight: 600;
      color: var(--text-primary);
    }

    .option-subtitle {
      font-size: 11px;
      color: var(--text-secondary);
    }

    /* MODERN TOGGLE SWITCH */
    .switch {
      position: relative;
      width: 40px;
      height: 22px;
      background: #1E293B;
      border-radius: 999px;
      transition: background-color 0.2s cubic-bezier(0.4, 0, 0.2, 1);
      flex-shrink: 0;
    }

    .switch::after {
      content: '';
      position: absolute;
      top: 3px;
      left: 3px;
      width: 16px;
      height: 16px;
      border-radius: 50%;
      background: #94A3B8;
      transition: transform 0.2s cubic-bezier(0.4, 0, 0.2, 1), background-color 0.2s;
    }

    .switch.active {
      background: var(--gold-primary);
    }

    .switch.active::after {
      transform: translateX(18px);
      background: #090D16;
    }

    /* FOOTER */
    .footer {
      padding: 12px 28px;
      border-top: 1px solid var(--border-subtle);
      display: flex;
      align-items: center;
      justify-content: space-between;
      background: rgba(10, 14, 23, 0.6);
      flex-shrink: 0;
    }

    .footer-note {
      font-size: 11px;
      color: var(--text-tertiary);
    }

    .action-buttons {
      display: flex;
      align-items: center;
      gap: 10px;
    }

    .btn-secondary {
      background: transparent;
      color: var(--text-secondary);
      border: 1px solid transparent;
      padding: 8px 18px;
      border-radius: 6px;
      font-size: 12.5px;
      font-weight: 500;
      cursor: pointer;
      transition: all 0.15s ease;
    }

    .btn-secondary:hover {
      color: var(--text-primary);
      background: var(--bg-surface);
      border-color: var(--border-subtle);
    }

    .btn-primary {
      background: var(--gold-gradient);
      color: #090D16;
      border: none;
      padding: 8px 24px;
      border-radius: 6px;
      font-size: 12.5px;
      font-weight: 700;
      cursor: pointer;
      transition: all 0.15s ease;
      box-shadow: 0 2px 10px var(--gold-glow);
    }

    .btn-primary:hover {
      box-shadow: 0 4px 18px rgba(245, 158, 11, 0.45);
      filter: brightness(1.06);
    }

    .btn-primary:active {
      transform: scale(0.98);
    }

    .btn-primary:disabled {
      opacity: 0.5;
      cursor: not-allowed;
      transform: none !important;
      box-shadow: none !important;
    }
  </style>
</head>
<body oncontextmenu="return false;">
  <!-- HEADER -->
  <header class="header">
    <div class="brand-wrap">
      <img src="data:image/png;base64,{{LOGO}}" alt="Logo Garudaku" class="brand-logo">
      <div class="brand-info">
        <div class="brand-title-row">
          <span class="brand-title">Pemasang Garudaku</span>
          <span class="brand-badge">v{{VERSION}}</span>
        </div>
        <span class="brand-desc">Bahasa Pemrograman Mandiri Indonesia • 64-bit Native Windows</span>
      </div>
    </div>
    <div class="header-tag">Ekosistem Siap Pasang</div>
  </header>

  <!-- MAIN GRID (WIDE 2 COLUMNS) -->
  <main class="main-grid">
    <!-- LEFT COLUMN: FOLDER + PROGRESS + TERMINAL -->
    <div class="col-left">
      <section>
        <div class="section-title">Folder Tujuan Pemasangan</div>
        <div class="dir-group">
          <input type="text" id="inputDir" class="dir-input" spellcheck="false" autocomplete="off">
          <button id="btnBrowse" class="btn-browse" onclick="onBrowseClick()">Jelajahi...</button>
        </div>
      </section>

      <section class="progress-section">
        <div class="section-title">Status & Log Aktivitas</div>
        <div class="progress-status-row">
          <div class="progress-status">
            <span id="statusDot" class="status-dot"></span>
            <span id="statusText">Siap memasang. Klik 'Pasang Sekarang'.</span>
          </div>
          <span id="percentText" class="progress-percent">0%</span>
        </div>

        <div class="progress-track">
          <div id="progressFill" class="progress-fill"></div>
        </div>

        <div id="terminalBox" class="terminal-box">
          <div class="terminal-line accent">Ekosistem Garudaku Mandiri v{{VERSION}} siap dipasang.</div>
        </div>
      </section>
    </div>

    <!-- RIGHT COLUMN: 4 INTEGRATION OPTIONS -->
    <div class="col-right">
      <div class="section-title">Integrasi & Konfigurasi Sistem</div>
      <div class="options-group">
        <div class="option-row" onclick="toggleOption('optPath')">
          <div class="option-texts">
            <span class="option-title">Tambahkan Garudaku ke PATH Lingkungan Windows</span>
            <span class="option-subtitle">Akses perintah garudaku langsung dari terminal PowerShell atau Command Prompt</span>
          </div>
          <div id="optPath" class="switch active"></div>
        </div>

        <div class="option-row" onclick="toggleOption('optAssoc')">
          <div class="option-texts">
            <span class="option-title">Asosiasikan berkas kode sumber .gku dengan Garudaku</span>
            <span class="option-subtitle">Jalankan berkas kode sumber Garudaku langsung dari Windows File Explorer</span>
          </div>
          <div id="optAssoc" class="switch active"></div>
        </div>

        <div class="option-row" onclick="toggleOption('optShortcut')">
          <div class="option-texts">
            <span class="option-title">Buat pintasan Terminal Garudaku di Desktop</span>
            <span class="option-subtitle">Pintasan praktis di Desktop untuk membuka sesi interaktif Garudaku REPL</span>
          </div>
          <div id="optShortcut" class="switch active"></div>
        </div>

        <div class="option-row" onclick="toggleOption('optEditor')">
          <div class="option-texts">
            <span class="option-title">Pasang Ekstensi Editor Resmi (VS Code & Editor Modern)</span>
            <span class="option-subtitle">Pewarnaan sintaks, cuplikan kode, & autokomplet .gku otomatis di editor</span>
          </div>
          <div id="optEditor" class="switch active"></div>
        </div>
      </div>
    </div>
  </main>

  <!-- FOOTER -->
  <footer class="footer">
    <div class="footer-note">Karya Ilham Hatta Manggala &bull; 100% Bebas Dependensi Eksternal &bull; Mandiri Indonesia</div>
    <div class="action-buttons">
      <button id="btnOpenFolder" class="btn-secondary" style="display:none;" onclick="onOpenFolderClick()">Buka Folder</button>
      <button id="btnCancel" class="btn-secondary" onclick="onCancelClick()">Batal</button>
      <button id="btnInstall" class="btn-primary" onclick="onInstallClick()">Pasang Sekarang</button>
    </div>
  </footer>

  <script>
    let options = {
      optPath: true,
      optAssoc: true,
      optShortcut: true,
      optEditor: true
    };
    let isInstalling = false;
    let isFinished = false;

    window.addEventListener('DOMContentLoaded', async () => {
      try {
        const defaultDir = await getDefaultDir();
        document.getElementById('inputDir').value = defaultDir;
      } catch (err) {
        console.error("Gagal mendapatkan default dir:", err);
      }
    });

    function toggleOption(key) {
      if (isInstalling || isFinished) return;
      options[key] = !options[key];
      const el = document.getElementById(key);
      if (options[key]) {
        el.classList.add('active');
      } else {
        el.classList.remove('active');
      }
    }

    async function onBrowseClick() {
      if (isInstalling || isFinished) return;
      try {
        const chosen = await browseFolder();
        if (chosen && chosen.trim() !== '') {
          document.getElementById('inputDir').value = chosen;
        }
      } catch (err) {
        console.error("Browse error:", err);
      }
    }

    async function onInstallClick() {
      if (isFinished) {
        const targetDir = document.getElementById('inputDir').value.trim();
        try {
          await openTerminal(targetDir);
        } catch (e) {
          await exitApp();
        }
        return;
      }

      if (isInstalling) return;

      const targetDir = document.getElementById('inputDir').value.trim();
      if (!targetDir) {
        alert("Silakan tentukan folder tujuan instalasi.");
        return;
      }

      isInstalling = true;

      document.getElementById('inputDir').disabled = true;
      document.getElementById('btnBrowse').disabled = true;
      document.getElementById('btnCancel').disabled = true;
      document.getElementById('btnInstall').disabled = true;
      document.getElementById('btnInstall').innerText = "Memasang...";
      document.getElementById('statusDot').classList.add('pulsing');

      try {
        await startInstall(targetDir, options.optPath, options.optAssoc, options.optShortcut, options.optEditor);
      } catch (err) {
        console.error("Install error:", err);
      }
    }

    async function onCancelClick() {
      try {
        await exitApp();
      } catch (err) {
        console.error(err);
      }
    }

    async function onOpenFolderClick() {
      const targetDir = document.getElementById('inputDir').value.trim();
      try {
        await openFolder(targetDir);
      } catch (err) {
        console.error(err);
      }
    }

    window.onInstallProgress = function(pct, status, logLine) {
      document.getElementById('progressFill').style.width = pct + '%';
      document.getElementById('percentText').innerText = pct + '%';
      document.getElementById('statusText').innerText = status;

      if (logLine) {
        const box = document.getElementById('terminalBox');
        const div = document.createElement('div');
        div.className = 'terminal-line' + (pct === 100 ? ' success' : '');
        div.innerText = logLine;
        box.appendChild(div);
        box.scrollTop = box.scrollHeight;
      }
    };

    window.onInstallCompleted = function() {
      isInstalling = false;
      isFinished = true;

      document.getElementById('statusDot').classList.remove('pulsing');
      document.getElementById('statusDot').classList.add('success');
      document.getElementById('progressFill').classList.add('success');

      document.getElementById('btnOpenFolder').style.display = 'inline-block';

      const btn = document.getElementById('btnInstall');
      btn.disabled = false;
      btn.innerText = "Buka Terminal Garudaku";

      const btnCancel = document.getElementById('btnCancel');
      btnCancel.disabled = false;
      btnCancel.innerText = "Tutup";
    };
  </script>
</body>
</html>`

	html := strings.ReplaceAll(tpl, "{{LOGO}}", b64Logo)
	html = strings.ReplaceAll(html, "{{VERSION}}", AppVersion)
	return html
}
