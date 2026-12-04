package main

import (
	"encoding/json"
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

func globalPustakaDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		dirs = append(dirs,
			filepath.Join(exeDir, "pustaka"),
			filepath.Join(exeDir, "..", "pustaka"),
		)
	}
	if gHome := os.Getenv("GARUDAKU_HOME"); gHome != "" {
		dirs = append(dirs, filepath.Join(gHome, "pustaka"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		dirs = append(dirs, filepath.Join(local, "Garudaku", "pustaka"))
	}
	return dirs
}

func findPrebuiltAndroidRuntime() string {
	var cands []string
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		cands = append(cands,
			filepath.Join(exeDir, "runtime", "android-arm64", "libgarudaku.so"),
			filepath.Join(exeDir, "..", "bin", "runtime", "android-arm64", "libgarudaku.so"),
			filepath.Join(exeDir, "..", "runtime", "android-arm64", "libgarudaku.so"),
		)
	}
	if gHome := os.Getenv("GARUDAKU_HOME"); gHome != "" {
		cands = append(cands, filepath.Join(gHome, "runtime", "android-arm64", "libgarudaku.so"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		cands = append(cands, filepath.Join(local, "Garudaku", "runtime", "android-arm64", "libgarudaku.so"))
	}
	for _, p := range cands {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func buildAndroidArm64Runtime(outBinaryPath string) (string, error) {
	compilerDir := findCompilerGoDir()
	if compilerDir == "" {
		if prebuilt := findPrebuiltAndroidRuntime(); prebuilt != "" {
			if data, err := os.ReadFile(prebuilt); err == nil {
				if writeErr := os.WriteFile(outBinaryPath, data, 0755); writeErr == nil {
					return "android/arm64 (prebuilt runtime)", nil
				}
			}
		}
		return "", fmt.Errorf("folder sumber 'bootstrap/compiler-go' dan runtime prebuilt tidak ditemukan")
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

		for _, subDir := range []string{"pustaka", "sumber", "publik", "konfig", "migrasi", "pasokan", "tampilan", "gerbang", "kendali", "layanan", "model", "rute"} {
			srcDir := subDir
			info, err := os.Stat(srcDir)
			if (err != nil || !info.IsDir()) && subDir == "pustaka" {
				for _, cand := range globalPustakaDirs() {
					if ci, cerr := os.Stat(cand); cerr == nil && ci.IsDir() {
						srcDir = cand
						info = ci
						err = nil
						break
					}
				}
			}
			if err == nil && info.IsDir() {
				_ = filepath.Walk(srcDir, func(p string, fi os.FileInfo, walkErr error) error {
					if walkErr != nil {
						return nil
					}
					rel, relErr := filepath.Rel(srcDir, p)
					if relErr != nil {
						return nil
					}
					dest := filepath.Join(proyekAssetDir, subDir, rel)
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
		appLabel := baseName
		if appLabel == "utama" {
			if wd, err := os.Getwd(); err == nil {
				if dirName := filepath.Base(wd); dirName != "" && dirName != "." && dirName != string(filepath.Separator) {
					appLabel = dirName
				}
			}
		}
		appPackage := ""
		if pkgBytes, err := os.ReadFile("paket.json"); err == nil {
			var pkg struct {
				NamaAplikasi string `json:"nama_aplikasi"`
				Nama         string `json:"nama"`
				IdPaket      string `json:"id_paket"`
			}
			if json.Unmarshal(pkgBytes, &pkg) == nil {
				if strings.TrimSpace(pkg.NamaAplikasi) != "" {
					appLabel = strings.TrimSpace(pkg.NamaAplikasi)
				} else if strings.TrimSpace(pkg.Nama) != "" {
					appLabel = strings.TrimSpace(pkg.Nama)
				}
				appPackage = strings.TrimSpace(pkg.IdPaket)
			}
		}
		if appPackage == "" {
			var slug strings.Builder
			for _, r := range strings.ToLower(appLabel) {
				if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
					slug.WriteRune(r)
				}
			}
			s := slug.String()
			if s == "" || (s[0] >= '0' && s[0] <= '9') {
				s = "app" + s
			}
			appPackage = "id.garudaku." + s
		}

		iconCands := []string{
			filepath.Join("publik", "gambar", "ikon_android.png"),
			filepath.Join("publik", "gambar", "icon.png"),
			filepath.Join("publik", "gambar", "garudaku.png"),
		}
		if exe, err := os.Executable(); err == nil {
			exeDir := filepath.Dir(exe)
			iconCands = append(iconCands, filepath.Join(exeDir, "..", "dok", "aset", "garudaku.png"))
		}
		if gHome := os.Getenv("GARUDAKU_HOME"); gHome != "" {
			iconCands = append(iconCands, filepath.Join(gHome, "garudaku.png"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			iconCands = append(iconCands, filepath.Join(local, "Garudaku", "garudaku.png"))
		}

		iconAttr := ""
		for _, candIcon := range iconCands {
			if b, err := os.ReadFile(candIcon); err == nil {
				resIconDir := filepath.Join(outDir, "app", "src", "main", "res", "mipmap-xxxhdpi")
				_ = os.MkdirAll(resIconDir, 0755)
				_ = os.WriteFile(filepath.Join(resIconDir, "ic_launcher.png"), b, 0644)
				iconAttr = "\n        android:icon=\"@mipmap/ic_launcher\""
				break
			}
		}

		manifestXML := `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="` + appPackage + `">
    <uses-sdk android:minSdkVersion="24" android:targetSdkVersion="34" />
    <uses-permission android:name="android.permission.INTERNET" />
    <application
        android:label="` + appLabel + `"` + iconAttr + `
        android:extractNativeLibs="true"
        android:usesCleartextTraffic="true"
        android:theme="@android:style/Theme.DeviceDefault.NoActionBar">
        <activity android:name="id.garudaku.app.MainActivity" android:exported="true">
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
import android.app.AlertDialog;
import android.content.ContentValues;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.print.PrintAttributes;
import android.print.PrintManager;
import android.provider.MediaStore;
import android.webkit.JavascriptInterface;
import android.webkit.JsResult;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

public class MainActivity extends Activity {
    private static final int FILE_CHOOSER_REQ = 1001;
    private Process garudakuProcess;
    private WebView webView;
    private ValueCallback<Uri[]> filePathCallback;

    public class GarudakuBridge {
        @JavascriptInterface
        public String simpanBerkas(String fileName, String content, String mimeType) {
            try {
                byte[] bytes = content.getBytes(StandardCharsets.UTF_8);
                if (Build.VERSION.SDK_INT >= 29) {
                    ContentValues values = new ContentValues();
                    values.put(MediaStore.Downloads.DISPLAY_NAME, fileName);
                    values.put(MediaStore.Downloads.MIME_TYPE, mimeType);
                    values.put(MediaStore.Downloads.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS);
                    Uri uri = getContentResolver().insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, values);
                    if (uri == null) return "ERR:Gagal membuat file di Download";
                    try (OutputStream os = getContentResolver().openOutputStream(uri)) {
                        os.write(bytes);
                    }
                    return "OK:Download/" + fileName;
                } else {
                    File dir = Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS);
                    if (!dir.exists()) dir.mkdirs();
                    File outFile = new File(dir, fileName);
                    try (FileOutputStream fos = new FileOutputStream(outFile)) {
                        fos.write(bytes);
                    }
                    return "OK:Download/" + fileName;
                }
            } catch (Exception e) {
                return "ERR:" + e.getMessage();
            }
        }

        @JavascriptInterface
        public void cetakHalaman() {
            runOnUiThread(() -> {
                try {
                    PrintManager pm = (PrintManager) getSystemService(PRINT_SERVICE);
                    if (pm != null && webView != null) {
                        pm.print("Dokumen-Garudaku", webView.createPrintDocumentAdapter("Dokumen-Garudaku"), new PrintAttributes.Builder().build());
                    }
                } catch (Exception ignored) {}
            });
        }
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        webView = new WebView(this);
        WebSettings settings = webView.getSettings();
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        webView.addJavascriptInterface(new GarudakuBridge(), "GarudakuAndroid");
        webView.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageFinished(WebView view, String url) {
                super.onPageFinished(view, url);
                view.evaluateJavascript("window.print = function(){ if(window.GarudakuAndroid){ window.GarudakuAndroid.cetakHalaman(); } };", null);
            }
        });
        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onJsAlert(WebView view, String url, String message, JsResult result) {
                new AlertDialog.Builder(MainActivity.this)
                    .setMessage(message)
                    .setPositiveButton("OK", (d, w) -> result.confirm())
                    .setOnCancelListener(d -> result.cancel())
                    .show();
                return true;
            }

            @Override
            public boolean onJsConfirm(WebView view, String url, String message, JsResult result) {
                new AlertDialog.Builder(MainActivity.this)
                    .setMessage(message)
                    .setPositiveButton("Ya", (d, w) -> result.confirm())
                    .setNegativeButton("Batal", (d, w) -> result.cancel())
                    .setOnCancelListener(d -> result.cancel())
                    .show();
                return true;
            }

            @Override
            public boolean onShowFileChooser(WebView webView, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (filePathCallback != null) {
                    filePathCallback.onReceiveValue(null);
                }
                filePathCallback = callback;
                Intent intent = params.createIntent();
                try {
                    startActivityForResult(intent, FILE_CHOOSER_REQ);
                } catch (Exception e) {
                    filePathCallback = null;
                    return false;
                }
                return true;
            }
        });
        setContentView(webView);

        new Thread(() -> {
            try {
                copyAssetDir("proyek", getFilesDir());
                File appFile = new File(getFilesDir(), "app.gku");

                String runtimeBin = getApplicationInfo().nativeLibraryDir + "/libgarudaku.so";
                ProcessBuilder pb = new ProcessBuilder(runtimeBin, "run", appFile.getAbsolutePath());
                pb.directory(getFilesDir());
                pb.redirectErrorStream(true);
                pb.environment().put("GARUDAKU_UI_MODE", "web");
                pb.environment().put("GARUDAKU_UI_PORT", "19450");
                garudakuProcess = pb.start();

                final StringBuilder logs = new StringBuilder();
                new Thread(() -> {
                    try (java.io.BufferedReader br = new java.io.BufferedReader(new java.io.InputStreamReader(garudakuProcess.getInputStream()))) {
                        String line;
                        while ((line = br.readLine()) != null) {
                            android.util.Log.i("Garudaku", line);
                            synchronized (logs) {
                                if (logs.length() < 4000) logs.append(line).append("\n");
                            }
                        }
                    } catch (Exception ignored) {}
                }).start();

                boolean ready = false;
                for (int i = 0; i < 60; i++) {
                    try {
                        HttpURLConnection conn = (HttpURLConnection) new URL("http://127.0.0.1:19450/").openConnection();
                        conn.setConnectTimeout(150);
                        if (conn.getResponseCode() == 200) {
                            ready = true;
                            break;
                        }
                    } catch (Exception ignored) {}
                    Thread.sleep(150);
                }

                if (ready) {
                    runOnUiThread(() -> webView.loadUrl("http://127.0.0.1:19450/"));
                } else {
                    String errOut;
                    synchronized (logs) { errOut = logs.toString(); }
                    final String html = "<html><body style='background:#0b0f19;color:#f8fafc;padding:24px;font-family:sans-serif;'><h3>Server Garudaku belum merespons</h3><pre style='white-space:pre-wrap;font-size:12px;'>" + errOut.replace("<", "&lt;") + "</pre></body></html>";
                    runOnUiThread(() -> webView.loadDataWithBaseURL(null, html, "text/html", "utf-8", null));
                }
            } catch (Exception e) {
                final String html = "<html><body style='background:#0b0f19;color:#f8fafc;padding:24px;font-family:sans-serif;'><h3>Gagal memulai Garudaku: " + String.valueOf(e.getMessage()).replace("<", "&lt;") + "</h3></body></html>";
                runOnUiThread(() -> webView.loadDataWithBaseURL(null, html, "text/html", "utf-8", null));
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
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        if (requestCode == FILE_CHOOSER_REQ && filePathCallback != null) {
            Uri[] results = WebChromeClient.FileChooserParams.parseResult(resultCode, data);
            filePathCallback.onReceiveValue(results);
            filePathCallback = null;
            return;
        }
        super.onActivityResult(requestCode, resultCode, data);
    }

    @Override
    public void onBackPressed() {
        if (webView != null && webView.canGoBack()) {
            webView.goBack();
            return;
        }
        super.onBackPressed();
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
