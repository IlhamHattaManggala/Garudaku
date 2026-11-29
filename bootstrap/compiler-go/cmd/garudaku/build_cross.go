package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/codegen"
)

func findCompilerGoDir() string {
	candidates := []string{
		filepath.Join("bootstrap", "compiler-go"),
		".",
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "bootstrap", "compiler-go"),
			filepath.Join(exeDir, "bootstrap", "compiler-go"),
		)
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "go.mod")); err == nil {
			if abs, err := filepath.Abs(c); err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

func findAndroidNDKClang() string {
	ndk := os.Getenv("ANDROID_NDK_HOME")
	if ndk == "" {
		sdk := os.Getenv("ANDROID_HOME")
		if sdk == "" {
			if local := os.Getenv("LOCALAPPDATA"); local != "" {
				sdk = filepath.Join(local, "Android", "Sdk")
			}
		}
		if sdk != "" {
			if entries, err := os.ReadDir(filepath.Join(sdk, "ndk")); err == nil && len(entries) > 0 {
				ndk = filepath.Join(sdk, "ndk", entries[len(entries)-1].Name())
			}
		}
	}
	if ndk == "" {
		return ""
	}
	tag := "linux-x86_64"
	ext := ""
	if runtime.GOOS == "windows" {
		tag = "windows-x86_64"
		ext = ".cmd"
	} else if runtime.GOOS == "darwin" {
		tag = "darwin-x86_64"
	}
	binDir := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", tag, "bin")
	matches, err := filepath.Glob(filepath.Join(binDir, "aarch64-linux-android*-clang"+ext))
	if err == nil && len(matches) > 0 {
		return matches[len(matches)-1]
	}
	return ""
}

func buildAndroidArm64Runtime(outBinaryPath string) (string, error) {
	compilerDir := findCompilerGoDir()
	if compilerDir == "" {
		return "", fmt.Errorf("folder sumber 'bootstrap/compiler-go' tidak ditemukan")
	}

	cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", outBinaryPath, "./cmd/garudaku")
	cmd.Dir = compilerDir
	env := os.Environ()

	ndkClang := findAndroidNDKClang()
	modeDesc := "linux/arm64 (static pure-Go)"
	if ndkClang != "" {
		modeDesc = "android/arm64 (Android NDK)"
		env = append(env, "GOOS=android", "GOARCH=arm64", "CGO_ENABLED=1", "CC="+ndkClang)
	} else {
		env = append(env, "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	}
	cmd.Env = env

	out, err := cmd.CombinedOutput()
	if err != nil {
		return modeDesc, fmt.Errorf("gagal kompilasi runtime ARM64 (%s): %v\n%s", modeDesc, err, string(out))
	}
	return modeDesc, nil
}

func runCrossPlatformBuild(program *ast.Program, filePath, outputDir, targetPlatform string) bool {
	baseName := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))

	switch targetPlatform {
	case "web", "pwa":
		outDir := outputDir
		if outDir == "" {
			outDir = filepath.Join("dist", baseName+"-web")
		}
		if err := os.MkdirAll(outDir, 0755); err != nil {
			fmt.Printf("Gagal membuat folder keluaran '%s': %v\n", outDir, err)
			os.Exit(1)
		}
		wasmPath := filepath.Join(outDir, baseName+".wasm")
		builder := codegen.NewNativeBuilder(codegen.PlatformWasm)
		if err := builder.Build(program, wasmPath); err != nil {
			fmt.Printf("Kesalahan kompilasi Web/PWA: %v\n", err)
			os.Exit(1)
		}
		manifest := fmt.Sprintf(`{
  "name": "%s (Garudaku)",
  "short_name": "%s",
  "start_url": "./%s.html",
  "display": "standalone",
  "background_color": "#0b0f19",
  "theme_color": "#0b0f19"
}
`, baseName, baseName, baseName)
		_ = os.WriteFile(filepath.Join(outDir, "manifest.json"), []byte(manifest), 0644)
		fmt.Printf("Kompilasi Lintas Platform [Web/PWA] berhasil!\n- Folder   : '%s'\n- Wasm     : '%s'\n- Manifest : '%s'\n",
			outDir, wasmPath, filepath.Join(outDir, "manifest.json"))
		return true

	case "android", "apk":
		outDir := outputDir
		if outDir == "" {
			outDir = filepath.Join("dist", baseName+"-android")
		}
		assetsDir := filepath.Join(outDir, "app", "src", "main", "assets")
		jniDir := filepath.Join(outDir, "app", "src", "main", "jniLibs", "arm64-v8a")
		javaDir := filepath.Join(outDir, "app", "src", "main", "java", "id", "garudaku", "app")

		for _, dir := range []string{assetsDir, jniDir, javaDir} {
			if err := os.MkdirAll(dir, 0755); err != nil {
				fmt.Printf("Gagal membuat folder Android '%s': %v\n", dir, err)
				os.Exit(1)
			}
		}

		// 1. Salin berkas sumber .gku ke assets/proyek/app.gku serta folder proyek Nusantara jika ada
		proyekAssetDir := filepath.Join(assetsDir, "proyek")
		_ = os.MkdirAll(proyekAssetDir, 0755)
		srcBytes, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
			os.Exit(1)
		}
		_ = os.WriteFile(filepath.Join(proyekAssetDir, "app.gku"), srcBytes, 0644)

		for _, subDir := range []string{"pustaka", "sumber", "publik", "konfig", "migrasi", "pasokan", "tampilan"} {
			if info, err := os.Stat(subDir); err == nil && info.IsDir() {
				_ = filepath.Walk(subDir, func(p string, fi os.FileInfo, walkErr error) error {
					if walkErr != nil {
						return nil
					}
					dest := filepath.Join(proyekAssetDir, p)
					if fi.IsDir() {
						return os.MkdirAll(dest, 0755)
					}
					if b, err := os.ReadFile(p); err == nil {
						_ = os.WriteFile(dest, b, 0644)
					}
					return nil
				})
			}
		}

		// 2. Bangun runtime Garudaku ARM64 ke jniLibs/arm64-v8a/libgarudaku.so
		runtimePath, err := filepath.Abs(filepath.Join(jniDir, "libgarudaku.so"))
		if err != nil {
			runtimePath = filepath.Join(jniDir, "libgarudaku.so")
		}
		modeDesc, rtErr := buildAndroidArm64Runtime(runtimePath)
		if rtErr != nil {
			fmt.Printf("Peringatan runtime ARM64: %v\n", rtErr)
		}

		// 3. AndroidManifest.xml (izinkan localhost HTTP loopback untuk WebView <-> Garudaku)
		manifestXML := `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="id.garudaku.app">
    <uses-permission android:name="android.permission.INTERNET" />
    <application
        android:label="` + baseName + `"
        android:usesCleartextTraffic="true"
        android:theme="@android:style/Theme.DeviceDefault.NoActionBar">
        <activity android:name=".MainActivity" android:exported="true">
            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>
        </activity>
    </application>
</manifest>
`
		_ = os.WriteFile(filepath.Join(outDir, "app", "src", "main", "AndroidManifest.xml"), []byte(manifestXML), 0644)

		// 4. MainActivity.java: jalankan libgarudaku.so + arahkan WebView ke http://127.0.0.1:19450
		mainActivity := `package id.garudaku.app;

import android.app.Activity;
import android.os.Bundle;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

public class MainActivity extends Activity {
    private Process garudakuProcess;
    private WebView webView;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        webView = new WebView(this);
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        webView.setWebViewClient(new WebViewClient());
        setContentView(webView);

        new Thread(() -> {
            try {
                copyAssetDir("proyek", getFilesDir());
                File appFile = new File(getFilesDir(), "app.gku");

                String runtimeBin = getApplicationInfo().nativeLibraryDir + "/libgarudaku.so";
                ProcessBuilder pb = new ProcessBuilder(runtimeBin, "run", appFile.getAbsolutePath());
                pb.directory(getFilesDir());
                pb.environment().put("GARUDAKU_UI_MODE", "web");
                pb.environment().put("GARUDAKU_UI_PORT", "19450");
                garudakuProcess = pb.start();

                for (int i = 0; i < 50; i++) {
                    try {
                        HttpURLConnection conn = (HttpURLConnection) new URL("http://127.0.0.1:19450/").openConnection();
                        conn.setConnectTimeout(150);
                        if (conn.getResponseCode() == 200) {
                            break;
                        }
                    } catch (Exception ignored) {}
                    Thread.sleep(120);
                }

                runOnUiThread(() -> webView.loadUrl("http://127.0.0.1:19450/"));
            } catch (Exception e) {
                final String msg = "Gagal memulai Garudaku: " + e.getMessage();
                runOnUiThread(() -> webView.loadData("<html><body style='background:#0b0f19;color:#f8fafc;padding:24px;font-family:sans-serif;'><h3>" + msg + "</h3></body></html>", "text/html", "utf-8"));
            }
        }).start();
    }

    private void copyAssetDir(String assetPath, File outDir) throws Exception {
        String[] entries = getAssets().list(assetPath);
        if (entries == null || entries.length == 0) {
            outDir.getParentFile().mkdirs();
            try (InputStream in = getAssets().open(assetPath);
                 FileOutputStream out = new FileOutputStream(outDir)) {
                byte[] buf = new byte[4096];
                int n;
                while ((n = in.read(buf)) > 0) {
                    out.write(buf, 0, n);
                }
            }
            return;
        }
        outDir.mkdirs();
        for (String entry : entries) {
            copyAssetDir(assetPath + "/" + entry, new File(outDir, entry));
        }
    }

    @Override
    protected void onDestroy() {
        if (garudakuProcess != null) {
            garudakuProcess.destroy();
        }
        super.onDestroy();
    }
}
`
		_ = os.WriteFile(filepath.Join(javaDir, "MainActivity.java"), []byte(mainActivity), 0644)

		rootGradle := `buildscript {
    repositories { google(); mavenCentral() }
    dependencies { classpath 'com.android.tools.build:gradle:8.2.2' }
}
allprojects { repositories { google(); mavenCentral() } }
`
		appGradle := `plugins { id 'com.android.application' }
android {
    namespace 'id.garudaku.app'
    compileSdk 34
    defaultConfig {
        applicationId "id.garudaku.app"
        minSdk 24
        targetSdk 34
        versionCode 1
        versionName "1.0"
        ndk { abiFilters "arm64-v8a" }
    }
}
`
		_ = os.WriteFile(filepath.Join(outDir, "build.gradle"), []byte(rootGradle), 0644)
		_ = os.WriteFile(filepath.Join(outDir, "settings.gradle"), []byte("rootProject.name = '"+baseName+"'\ninclude ':app'\n"), 0644)
		_ = os.WriteFile(filepath.Join(outDir, "app", "build.gradle"), []byte(appGradle), 0644)

		apkPath, apkErr := buildSignedAPKDirect(outDir, baseName, runtimePath)
		if apkErr != nil {
			fmt.Printf("Proyek Lintas Platform [Android Standalone] berhasil dibuat!\n- Proyek Gradle : '%s'\n- Runtime ARM64 : '%s' [%s]\n- Kode Aplikasi : '%s'\n- Info APK      : %v\n",
				outDir, runtimePath, modeDesc, filepath.Join(assetsDir, "app.gku"), apkErr)
			return true
		}

		fmt.Printf("Kompilasi Lintas Platform [Android APK] berhasil!\n- Berkas APK    : '%s'\n- Runtime ARM64 : '%s' [%s]\n- Kode Aplikasi : '%s'\n- Jalankan HP   : garudaku run %s --android\n",
			apkPath, runtimePath, modeDesc, filepath.Join(assetsDir, "app.gku"), filePath)
		return true
	}

	return false
}

func resolveDesktopTarget(targetPlatform string) string {
	if targetPlatform == "desktop" {
		if runtime.GOOS == "windows" {
			return "windows"
		}
		return "linux"
	}
	return targetPlatform
}
