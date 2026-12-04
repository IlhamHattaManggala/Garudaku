package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func findAndroidSDK() string {
	if sdk := os.Getenv("ANDROID_HOME"); sdk != "" {
		return sdk
	}
	if sdk := os.Getenv("ANDROID_SDK_ROOT"); sdk != "" {
		return sdk
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidate := filepath.Join(local, "Android", "Sdk")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, sub := range []string{filepath.Join("Android", "Sdk"), filepath.Join("Library", "Android", "sdk")} {
			candidate := filepath.Join(home, sub)
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}
	return ""
}

func latestSubdir(parent string) string {
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) == 0 {
		return ""
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return filepath.Join(parent, names[len(names)-1])
}

func findKeytool() string {
	if p, err := exec.LookPath("keytool"); err == nil {
		return p
	}
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		ext := ""
		if runtime.GOOS == "windows" {
			ext = ".exe"
		}
		p := filepath.Join(jh, "bin", "keytool"+ext)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	matches, _ := filepath.Glob(`C:\Program Files\Java\*\bin\keytool.exe`)
	if len(matches) > 0 {
		sort.Strings(matches)
		return matches[len(matches)-1]
	}
	return ""
}

func addFileToZip(zw *zip.Writer, diskPath, zipPath string, store bool) error {
	f, err := os.Open(diskPath)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = filepath.ToSlash(zipPath)
	if store {
		hdr.Method = zip.Store
	} else {
		hdr.Method = zip.Deflate
	}
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}

func mergeIntoAPK(baseAPK, outAPK string, extraFiles []struct {
	diskPath string
	zipPath  string
	store    bool
}) error {
	r, err := zip.OpenReader(baseAPK)
	if err != nil {
		return err
	}
	defer r.Close()

	out, err := os.Create(outAPK)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		hdr := f.FileHeader
		hdr.Name = strings.ReplaceAll(hdr.Name, "\\", "/")
		w, err := zw.CreateHeader(&hdr)
		if err != nil {
			rc.Close()
			return err
		}
		if _, err := io.Copy(w, rc); err != nil {
			rc.Close()
			return err
		}
		rc.Close()
	}
	for _, ef := range extraFiles {
		if err := addFileToZip(zw, ef.diskPath, ef.zipPath, ef.store); err != nil {
			return err
		}
	}
	return zw.Close()
}

func buildSignedAPKDirect(projDir, baseName, runtimePath string) (string, error) {
	sdk := findAndroidSDK()
	if sdk == "" {
		return "", fmt.Errorf("Android SDK tidak ditemukan")
	}
	btDir := latestSubdir(filepath.Join(sdk, "build-tools"))
	platDir := latestSubdir(filepath.Join(sdk, "platforms"))
	if btDir == "" || platDir == "" {
		return "", fmt.Errorf("build-tools atau platforms Android SDK tidak lengkap di %s", sdk)
	}

	extExe := ""
	extBat := ""
	if runtime.GOOS == "windows" {
		extExe = ".exe"
		extBat = ".bat"
	}

	aapt2 := filepath.Join(btDir, "aapt2"+extExe)
	d8 := filepath.Join(btDir, "d8"+extBat)
	zipalign := filepath.Join(btDir, "zipalign"+extExe)
	apksigner := filepath.Join(btDir, "apksigner"+extBat)
	androidJar := filepath.Join(platDir, "android.jar")

	buildTmp := filepath.Join(projDir, "build-direct")
	classesDir := filepath.Join(buildTmp, "classes")
	dexDir := filepath.Join(buildTmp, "dex")
	_ = os.RemoveAll(buildTmp)
	_ = os.MkdirAll(classesDir, 0755)
	_ = os.MkdirAll(dexDir, 0755)

	manifestPath := filepath.Join(projDir, "app", "src", "main", "AndroidManifest.xml")
	assetsDir := filepath.Join(projDir, "app", "src", "main", "assets")
	javaSrc := filepath.Join(projDir, "app", "src", "main", "java", "id", "garudaku", "app", "MainActivity.java")

	baseAPK := filepath.Join(buildTmp, "base.apk")
	linkArgs := []string{"link", "-o", baseAPK, "-I", androidJar, "--manifest", manifestPath, "-A", assetsDir}
	iconPng := filepath.Join(projDir, "app", "src", "main", "res", "mipmap-xxxhdpi", "ic_launcher.png")
	if _, err := os.Stat(iconPng); err == nil {
		resFlatDir := filepath.Join(buildTmp, "resflat")
		_ = os.MkdirAll(resFlatDir, 0755)
		if out, err := exec.Command(aapt2, "compile", iconPng, "-o", resFlatDir).CombinedOutput(); err != nil {
			return "", fmt.Errorf("aapt2 compile ikon gagal: %v\n%s", err, string(out))
		}
		if flats, err := filepath.Glob(filepath.Join(resFlatDir, "*.flat")); err == nil {
			for _, fl := range flats {
				linkArgs = append(linkArgs, "-R", fl)
			}
		}
	}
	if out, err := exec.Command(aapt2, linkArgs...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("aapt2 link gagal: %v\n%s", err, string(out))
	}

	if out, err := exec.Command("javac", "--release", "11", "-cp", androidJar, "-d", classesDir, javaSrc).CombinedOutput(); err != nil {
		return "", fmt.Errorf("javac gagal: %v\n%s", err, string(out))
	}

	classFiles, _ := filepath.Glob(filepath.Join(classesDir, "id", "garudaku", "app", "*.class"))
	d8Args := append([]string{"--output", dexDir, "--lib", androidJar}, classFiles...)
	if out, err := exec.Command(d8, d8Args...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("d8 gagal: %v\n%s", err, string(out))
	}

	unalignedAPK := filepath.Join(buildTmp, "unaligned.apk")
	extras := []struct {
		diskPath string
		zipPath  string
		store    bool
	}{
		{diskPath: filepath.Join(dexDir, "classes.dex"), zipPath: "classes.dex", store: false},
		{diskPath: runtimePath, zipPath: "lib/arm64-v8a/libgarudaku.so", store: true},
	}
	if err := mergeIntoAPK(baseAPK, unalignedAPK, extras); err != nil {
		return "", fmt.Errorf("gagal mengemas APK: %v", err)
	}

	alignedAPK := filepath.Join(buildTmp, "aligned.apk")
	if out, err := exec.Command(zipalign, "-p", "-f", "4", unalignedAPK, alignedAPK).CombinedOutput(); err != nil {
		return "", fmt.Errorf("zipalign gagal: %v\n%s", err, string(out))
	}

	keystorePath := filepath.Join(projDir, "debug.keystore")
	if _, err := os.Stat(keystorePath); os.IsNotExist(err) {
		keytool := findKeytool()
		if keytool == "" {
			return "", fmt.Errorf("keytool tidak ditemukan untuk membuat debug.keystore")
		}
		if out, err := exec.Command(keytool, "-genkeypair", "-v",
			"-keystore", keystorePath, "-storepass", "android",
			"-alias", "androiddebugkey", "-keypass", "android",
			"-keyalg", "RSA", "-keysize", "2048", "-validity", "10000",
			"-dname", "CN=Android Debug,O=Android,C=ID").CombinedOutput(); err != nil {
			return "", fmt.Errorf("keytool gagal: %v\n%s", err, string(out))
		}
	}

	finalAPK := filepath.Join("dist", baseName+".apk")
	if out, err := exec.Command(apksigner, "sign",
		"--ks", keystorePath, "--ks-pass", "pass:android",
		"--ks-key-alias", "androiddebugkey", "--key-pass", "pass:android",
		"--out", finalAPK, alignedAPK).CombinedOutput(); err != nil {
		return "", fmt.Errorf("apksigner gagal: %v\n%s", err, string(out))
	}

	return finalAPK, nil
}

func runAPKOnAndroidDevice(apkPath string, streamLogs bool) {
	sdk := findAndroidSDK()
	if sdk == "" {
		fmt.Println("Android SDK tidak ditemukan untuk menjalankan adb.")
		os.Exit(1)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	adb := filepath.Join(sdk, "platform-tools", "adb"+ext)
	if _, err := os.Stat(adb); err != nil {
		fmt.Printf("adb tidak ditemukan di '%s'\n", adb)
		os.Exit(1)
	}

	devOut, err := exec.Command(adb, "devices").CombinedOutput()
	if err != nil {
		fmt.Printf("Gagal menjalankan adb devices: %v\n", err)
		os.Exit(1)
	}

	hasDevice := false
	for _, line := range strings.Split(string(devOut), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, "\tdevice") || strings.Contains(line, " device") && !strings.HasPrefix(line, "List of") {
			hasDevice = true
			break
		}
	}
	if !hasDevice {
		fmt.Printf("APK sudah siap di '%s', tetapi belum ada HP Android/Emulator yang terhubung via USB Debugging (adb devices kosong).\n", apkPath)
		os.Exit(1)
	}

	fmt.Printf("Memasang '%s' ke perangkat Android...\n", apkPath)
	if out, err := exec.Command(adb, "install", "-r", apkPath).CombinedOutput(); err != nil {
		fmt.Printf("Gagal install APK: %v\n%s\n", err, string(out))
		os.Exit(1)
	}
	appPkg := "id.garudaku.app"
	baseName := strings.TrimSuffix(filepath.Base(apkPath), filepath.Ext(apkPath))
	manifestPath := filepath.Join(filepath.Dir(apkPath), baseName+"-android", "app", "src", "main", "AndroidManifest.xml")
	if mb, err := os.ReadFile(manifestPath); err == nil {
		ms := string(mb)
		if idx := strings.Index(ms, `package="`); idx != -1 {
			rest := ms[idx+9:]
			if end := strings.Index(rest, `"`); end != -1 && end > 0 {
				appPkg = rest[:end]
			}
		}
	}

	fmt.Println("Menjalankan aplikasi Garudaku di perangkat Android...")
	if out, err := exec.Command(adb, "shell", "am", "start", "-n", appPkg+"/id.garudaku.app.MainActivity").CombinedOutput(); err != nil {
		fmt.Printf("Gagal membuka aplikasi: %v\n%s\n", err, string(out))
		os.Exit(1)
	}
	fmt.Println("Aplikasi Garudaku berhasil dijalankan di Android!")
	if streamLogs {
		fmt.Println("Memantau log langsung dari perangkat (Tekan Ctrl+C untuk berhenti)...")
		logCmd := exec.Command(adb, "logcat", "-s", "Garudaku:I", "AndroidRuntime:E")
		logCmd.Stdout = os.Stdout
		logCmd.Stderr = os.Stderr
		_ = logCmd.Run()
	} else {
		fmt.Println("Pantau log langsung: garudaku run --android --logs")
	}
}
