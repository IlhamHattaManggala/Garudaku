package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"garudaku/bootstrap/internal/banner"
	"garudaku/bootstrap/internal/codegen"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/docgen"
	"garudaku/bootstrap/internal/evaluator"
	"garudaku/bootstrap/internal/formatter"
	"garudaku/bootstrap/internal/ir"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/linter"
	"garudaku/bootstrap/internal/lsp"
	"garudaku/bootstrap/internal/optimizer"
	"garudaku/bootstrap/internal/packagemgr"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/repl"
	"garudaku/bootstrap/internal/scaffold"
	"garudaku/bootstrap/internal/security"
	"garudaku/bootstrap/internal/semantic"
	"garudaku/bootstrap/internal/stdlib"
	"garudaku/bootstrap/internal/token"
)

const (
	Version = "1.0.0"
	Banner  = "Garudaku version " + Version
)

func isUpdateReady() bool {
	envVal := strings.TrimSpace(os.Getenv("GARUDAKU_UPDATE_READY"))
	if envVal == "1" || envVal == "true" || envVal == "ready" {
		return true
	}
	exePath, err := os.Executable()
	if err == nil {
		updateMarker := filepath.Join(filepath.Dir(exePath), ".update_ready")
		if _, err := os.Stat(updateMarker); err == nil {
			return true
		}
	}
	homeDir, err := os.UserHomeDir()
	if err == nil {
		updateMarker := filepath.Join(homeDir, ".garudaku", "update_ready")
		if _, err := os.Stat(updateMarker); err == nil {
			return true
		}
	}
	return false
}

func getVersionString() string {
	v := fmt.Sprintf("Garudaku version %s", Version)
	if isUpdateReady() {
		v += " (update ready)"
	}
	return v
}

func main() {
	initConsoleOutput()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// Dukungan sintaks modern buat:<jenis> (contoh: garudaku buat:model Pengguna)
	if strings.HasPrefix(command, "buat:") || strings.HasPrefix(command, "make:") {
		prefix := "buat:"
		if strings.HasPrefix(command, "make:") {
			prefix = "make:"
		}
		kind := strings.TrimPrefix(command, prefix)
		if kind == "docker" || kind == "kontainer" {
			targetName := "."
			if len(os.Args) >= 3 {
				targetName = os.Args[2]
			}
			runMakeScaffold(kind, targetName)
			return
		}
		if len(os.Args) < 3 {
			fmt.Printf("Penggunaan: garudaku %s%s <nama>\n", prefix, kind)
			os.Exit(1)
		}
		runMakeScaffold(kind, os.Args[2])
		return
	}

	switch command {
	case "repl":
		repl.Start(os.Stdin, os.Stdout, Version)

	case "fmt":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku fmt <berkas.gku> [-w]")
			os.Exit(1)
		}
		writeInPlace := len(os.Args) >= 4 && os.Args[3] == "-w"
		runFormat(os.Args[2], writeInPlace)

	case "proyek":
		if len(os.Args) < 4 || os.Args[2] != "baru" {
			fmt.Println("Penggunaan: garudaku proyek baru <nama_proyek>")
			os.Exit(1)
		}
		runNewProject(os.Args[3])

	case "paket":
		if len(os.Args) < 3 {
			fmt.Println("Penggunaan: garudaku paket [tambah <nama> | pasang | perbarui]")
			os.Exit(1)
		}
		runPackageManager(os.Args[2:])

	case "buat", "make":
		if len(os.Args) >= 3 && (os.Args[2] == "docker" || os.Args[2] == "kontainer") {
			targetName := "."
			if len(os.Args) >= 4 {
				targetName = os.Args[3]
			}
			runMakeScaffold(os.Args[2], targetName)
			break
		}
		if len(os.Args) < 4 {
			fmt.Println("Penggunaan: garudaku buat [crud|model|kendali|pasokan|layanan|gerbang|migrasi|docker] <nama>")
			fmt.Println("Atau format modern: garudaku buat:<jenis> <nama>")
			os.Exit(1)
		}
		runMakeScaffold(os.Args[2], os.Args[3])

	case "rute", "route":
		target := ""
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		runRoutes(target)

	case "migrasi", "migrate":
		if len(os.Args) < 3 {
			fmt.Println("Penggunaan: garudaku migrasi [buat <nama> | jalankan [<berkas>] [--pasokan] | kembali | status] [-db <jalur.db>]")
			os.Exit(1)
		}
		runMigration(os.Args[2:])

	case "pasokan", "bibit", "seed":
		targetFile := ""
		dbPath := ""
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if (arg == "-db" || arg == "--db") && i+1 < len(os.Args) {
				dbPath = os.Args[i+1]
				i++
			} else if arg != "jalankan" && arg != "seed" && !strings.HasPrefix(arg, "-") && targetFile == "" {
				targetFile = arg
			}
		}
		if err := scaffold.RunSeeders(dbPath, targetFile); err != nil {
			fmt.Printf("Kesalahan pasokan data: %v\n", err)
			os.Exit(1)
		}

	case "pantau", "watch":
		targetFile := ""
		cliArgs := []string{}
		if len(os.Args) >= 3 && !strings.HasPrefix(os.Args[2], "-") {
			targetFile = os.Args[2]
			if len(os.Args) > 3 {
				cliArgs = os.Args[3:]
			}
		} else if len(os.Args) > 2 {
			cliArgs = os.Args[2:]
		}
		runWatch(targetFile, cliArgs)

	case "run", "jalankan":
		targetFile := ""
		cliArgs := []string{}
		isWatch := false
		androidRun := false
		desktopRun := false
		androidLogs := false
		for i := 2; i < len(os.Args); i++ {
			if os.Args[i] == "--help" || os.Args[i] == "-h" {
				fmt.Println("Penggunaan: garudaku run [berkas.gku] [opsi]")
				fmt.Println("Opsi:")
				fmt.Println("  --android            Kompilasi APK, pasang, dan jalankan di perangkat Android")
				fmt.Println("  --logs               Ikuti log langsung dari perangkat Android (dengan --android)")
				fmt.Println("  --desktop            Jalankan dalam mode antarmuka desktop")
				fmt.Println("  --pantau, -w         Jalankan dengan Live Reload saat file berubah")
				return
			} else if os.Args[i] == "--pantau" || os.Args[i] == "-w" || os.Args[i] == "-pantau" {
				isWatch = true
			} else if os.Args[i] == "--logs" || os.Args[i] == "-logs" {
				androidLogs = true
			} else if os.Args[i] == "--desktop" || os.Args[i] == "--target=desktop" {
				desktopRun = true
			} else if os.Args[i] == "--android" || os.Args[i] == "--target=android" || os.Args[i] == "-target=android" {
				androidRun = true
			} else if (os.Args[i] == "--target" || os.Args[i] == "-target") && i+1 < len(os.Args) && strings.ToLower(os.Args[i+1]) == "android" {
				androidRun = true
				i++
			} else if targetFile == "" && !strings.HasPrefix(os.Args[i], "-") {
				targetFile = os.Args[i]
			} else {
				cliArgs = append(cliArgs, os.Args[i])
			}
		}
		if desktopRun {
			_ = os.Setenv("GARUDAKU_UI_MODE", "desktop")
		}
		if androidRun {
			entryFile, err := resolveEntryPoint(targetFile)
			if err != nil {
				fmt.Printf("Kesalahan: %v\n", err)
				os.Exit(1)
			}
			runBuild(entryFile, "", "android", 0)
			baseName := strings.TrimSuffix(filepath.Base(entryFile), filepath.Ext(entryFile))
			runAPKOnAndroidDevice(filepath.Join("dist", baseName+".apk"), androidLogs)
			return
		}
		if isWatch {
			runWatch(targetFile, cliArgs)
			return
		}

		entryFile, err := resolveEntryPoint(targetFile)
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
		stdlib.SetCLIArgs(cliArgs)
		runExecute(entryFile)

	case "uji":
		target := "."
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		runTests(target)

	case "build":
		targetFile := ""
		argStart := 2
		if len(os.Args) >= 3 && !strings.HasPrefix(os.Args[2], "-") {
			targetFile = os.Args[2]
			argStart = 3
		}
		entryFile, err := resolveEntryPoint(targetFile)
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}

		outFile := ""
		targetPlatform := "windows"
		optLevel := 0
		for i := argStart; i < len(os.Args); i++ {
			if os.Args[i] == "-o" && i+1 < len(os.Args) {
				outFile = os.Args[i+1]
				i++
			} else if (os.Args[i] == "--target" || os.Args[i] == "-target") && i+1 < len(os.Args) {
				targetPlatform = strings.ToLower(os.Args[i+1])
				i++
			} else if strings.HasPrefix(os.Args[i], "--target=") {
				targetPlatform = strings.ToLower(strings.TrimPrefix(os.Args[i], "--target="))
			} else if strings.HasPrefix(os.Args[i], "-target=") {
				targetPlatform = strings.ToLower(strings.TrimPrefix(os.Args[i], "-target="))
			} else if os.Args[i] == "-O" || os.Args[i] == "-O1" {
				optLevel = 1
			} else if os.Args[i] == "-O2" || os.Args[i] == "-O3" {
				optLevel = 2
			}
		}
		runBuild(entryFile, outFile, targetPlatform, optLevel)

	case "patok", "benchmark":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku patok <berkas.gku> [-i <jumlah_iterasi>]")
			os.Exit(1)
		}
		iter := 500
		for i := 3; i < len(os.Args); i++ {
			if (os.Args[i] == "-i" || os.Args[i] == "-iterasi") && i+1 < len(os.Args) {
				fmt.Sscanf(os.Args[i+1], "%d", &iter)
				i++
			}
		}
		runBenchmark(os.Args[2], iter)

	case "wasm":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku wasm <berkas.gku> [-o <keluaran.wasm>]")
			os.Exit(1)
		}
		outFile := ""
		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-o" && i+1 < len(os.Args) {
				outFile = os.Args[i+1]
				i++
			}
		}
		runBuild(os.Args[2], outFile, "wasm", 0)

	case "lsp":
		server := lsp.NewServer(os.Stdin, os.Stdout)
		if err := server.Serve(); err != nil {
			fmt.Fprintf(os.Stderr, "LSP server error: %v\n", err)
			os.Exit(1)
		}

	case "dok":
		target := "."
		outDir := "dok"
		if len(os.Args) >= 3 && !strings.HasPrefix(os.Args[2], "-") {
			target = os.Args[2]
		}
		for i := 2; i < len(os.Args); i++ {
			if os.Args[i] == "-o" && i+1 < len(os.Args) {
				outDir = os.Args[i+1]
				i++
			}
		}
		runDocgen(target, outDir)

	case "lint", "telaah":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku lint <berkas.gku>")
			os.Exit(1)
		}
		runLinter(os.Args[2])

	case "audit":
		target := "."
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		runAudit(target)

	case "ir":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku ir <berkas.gku>")
			os.Exit(1)
		}
		runIR(os.Args[2])

	case "tokens":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku tokens <berkas.gku>")
			os.Exit(1)
		}
		runTokens(os.Args[2])

	case "ast":
		if len(os.Args) < 3 {
			fmt.Println("Kesalahan: Jalur berkas .gku harus dicantumkan.")
			fmt.Println("Penggunaan: garudaku ast <berkas.gku>")
			os.Exit(1)
		}
		runAST(os.Args[2])

	case "check":
		targetFile := ""
		if len(os.Args) >= 3 {
			targetFile = os.Args[2]
		}
		entryFile, err := resolveEntryPoint(targetFile)
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
		runCheck(entryFile)

	case "info":
		runInfo()

	case "version", "-v", "--version", "versi", "-versi", "--versi":
		fmt.Println(getVersionString())

	case "help", "-h", "--help":
		printUsage()

	default:
		fmt.Printf("Perintah tidak dikenal: '%s'\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	banner.PrintBanner(getVersionString())
	fmt.Println("Penggunaan:")
	fmt.Println("  garudaku <perintah> [argumen...]")
	fmt.Println("\nPerintah Inti & Eksekusi:")
	fmt.Println("  jalankan / run [berkas.gku]   Mengeksekusi program Garudaku atau peladen aplikasi secara langsung")
	fmt.Println("  pantau [berkas.gku]           Menjalankan aplikasi dalam mode Live Reload (otomatis muat ulang)")
	fmt.Println("  uji    [berkas/folder]        Menjalankan pengujian otomatis unit test (*_uji.gku)")
	fmt.Println("  build  <berkas.gku> [-o ...]  Mengompilasi program ke binary native (Windows/Linux/ARM64/Wasm)")
	fmt.Println("  wasm   <berkas.gku> [-o ...]  Mengompilasi program ke WebAssembly (.wasm) & HTML runner")
	fmt.Println("  repl                          Membuka terminal interaktif Garudaku REPL")
	fmt.Println("  check  <berkas.gku>           Memvalidasi sintaks dan tipe data program")
	fmt.Println("  patok  <berkas.gku> [-i ...]  Mengukur tolok ukur kecepatan eksekusi & alokasi RAM")
	fmt.Println("\nPerkakas Developer & Analisis:")
	fmt.Println("  lsp                           Menjalankan server Language Server Protocol (LSP)")
	fmt.Println("  dok    [berkas/folder] [-o]   Menghasilkan situs dokumentasi HTML otomatis")
	fmt.Println("  lint   <berkas.gku>           Menelaah kualitas kode dan mendeteksi potensi masalah")
	fmt.Println("  audit  [berkas/folder]        Audit keamanan kode sumber dan integritas dependensi")
	fmt.Println("  fmt    <berkas.gku> [-w]      Memformat kode sesuai standar kanonikal (-w tulis langsung)")
	fmt.Println("\nManajemen Proyek & Paket:")
	fmt.Println("  proyek baru <nama>            Membuat proyek aplikasi Garudaku baru")
	fmt.Println("  paket  tambah <nama>          Menambahkan dependensi pustaka ke proyek")
	fmt.Println("  paket  pasang                 Memasang dependensi yang terdaftar di paket.json")
	fmt.Println("  paket  perbarui               Memperbarui dependensi proyek")
	fmt.Println("\nPerkakas Web & Cetak Biru (Scaffolding):")
	fmt.Println("  buat:crud    <nama>           Membuat perancah CRUD lengkap (Model, Kendali, Migrasi, Pasokan, Tampilan)")
	fmt.Println("  buat:model   <nama>           Membuat berkas model entitas data fluent (sumber/model/)")
	fmt.Println("  buat:kendali <nama>           Membuat berkas kendali alur bisnis MVC (sumber/kendali/)")
	fmt.Println("  buat:pasokan <nama>           Membuat berkas pasokan data awal seeder (sumber/pasokan/)")
	fmt.Println("  buat:layanan <nama>           Membuat berkas layanan logika proses bisnis (sumber/layanan/)")
	fmt.Println("  buat:gerbang <nama>           Membuat berkas gerbang penyaring akses middleware (sumber/gerbang/)")
	fmt.Println("  buat:migrasi <nama>           Membuat berkas skema migrasi basis data berstempel waktu (sumber/migrasi/)")
	fmt.Println("  rute   [jalur]                Menampilkan tabel seluruh endpoint rute terdaftar")
	fmt.Println("  migrasi jalankan [<berkas>]   Mengeksekusi seluruh migrasi atau berkas tertentu [--pasokan]")
	fmt.Println("  migrasi segar [--pasokan]     Mereset basis data dan menjalankan ulang seluruh migrasi")
	fmt.Println("  migrasi kembali               Memutar balik (rollback) migrasi terakhir")
	fmt.Println("  migrasi status                Menampilkan status seluruh berkas migrasi")
	fmt.Println("  pasokan jalankan [<berkas>]   Memasok data awal ke basis data (seluruhnya atau 1 berkas)")
	fmt.Println("\nAnalisis Tingkat Rendah & Diagnostik:")
	fmt.Println("  ir     <berkas.gku>           Menampilkan Intermediate Representation (Three-Address Code)")
	fmt.Println("  ast    <berkas.gku>           Menampilkan struktur pohon sintaksis abstrak (AST)")
	fmt.Println("  tokens <berkas.gku>           Memindai dan menampilkan seluruh token leksikal")
	fmt.Println("  info                          Menampilkan informasi detail lingkungan kompilator & pustaka")
	fmt.Println("  version                       Menampilkan informasi versi compiler")
	fmt.Println("  help                          Menampilkan panduan ini")
}

func runInfo() {
	fmt.Println("============================================================")
	fmt.Println("INFORMASI SISTEM & LINGKUNGAN GARUDAKU")
	fmt.Println("============================================================")
	fmt.Printf("Versi Garudaku   : %s\n", getVersionString())
	fmt.Println("Pengembang Utama : Ilham Hatta Manggala (https://ilhamhattamanggala.my.id)")
	fmt.Printf("Arsitektur Host  : %s (%s)\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("Jumlah CPU Inti  : %d\n", runtime.NumCPU())

	exePath, err := os.Executable()
	if err == nil {
		fmt.Printf("Lokasi Biner     : %s\n", exePath)
	}

	mandiriPath := filepath.Join(filepath.Dir(exePath), "garudaku_mandiri.exe")
	if _, err := os.Stat(mandiriPath); err == nil {
		fmt.Printf("Kompiler Mandiri : Tersedia (%s)\n", mandiriPath)
	} else {
		fmt.Println("Kompiler Mandiri : Belum dibangun (Gunakan 'bootstrap/scripts/bootstrap.ps1')")
	}

	fmt.Println("\nTarget Kompilasi Mesin Didukung:")
	fmt.Println("  * Windows x86-64 AMD64 (PE32+ .exe native)")
	fmt.Println("  * Linux x86-64 AMD64   (ELF64 native)")
	fmt.Println("  * Linux ARM64 AArch64  (ELF64 native)")
	fmt.Println("  * WebAssembly MVP      (.wasm + .html runner)")

	fmt.Println("\nModul Pustaka Standar Resmi Bawaan (17 Modul):")
	builtinList := []string{
		"matematika", "teks", "berkas", "waktu", "sistem",
		"json", "jaringan", "daftar", "peta", "kripto",
		"templat", "basisdata", "sql", "terminal", "arsip",
		"ffi", "antarmuka",
	}
	fmt.Printf("  %s\n", strings.Join(builtinList, ", "))

	fmt.Println("\nModul Pustaka Murni Garudaku Terdeteksi (pustaka/*.gku):")
	pustakaDir := "pustaka"
	if fi, err := os.Stat(pustakaDir); err == nil && fi.IsDir() {
		entries, _ := os.ReadDir(pustakaDir)
		var pureList []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".gku") {
				pureList = append(pureList, strings.TrimSuffix(e.Name(), ".gku"))
			}
		}
		if len(pureList) > 0 {
			fmt.Printf("  %s\n", strings.Join(pureList, ", "))
		} else {
			fmt.Println("  (Belum ada berkas modul di folder pustaka/)")
		}
	} else {
		fmt.Println("  (Folder pustaka/ tidak ditemukan)")
	}
	fmt.Println("============================================================")
}

func runFormat(filePath string, writeInPlace bool) {
	fmtter := formatter.NewFormatter()
	formatted, err := fmtter.FormatFile(filePath, writeInPlace)
	if err != nil {
		fmt.Printf("Gagal memformat: %v\n", err)
		os.Exit(1)
	}

	if writeInPlace {
		fmt.Printf("Berkas '%s' berhasil diformat.\n", filePath)
	} else {
		fmt.Print(formatted)
	}
}

func runNewProject(name string) {
	mgr := packagemgr.NewManager()
	err := mgr.NewProject(name)
	if err != nil {
		fmt.Printf("Gagal membuat proyek: %v\n", err)
		os.Exit(1)
	}
	_, _ = scaffold.CreateDockerFiles(name, name)

	fmt.Printf("Proyek Garudaku '%s' berhasil dibuat (siap Docker)!\n\n", name)
	fmt.Println("Langkah selanjutnya:")
	fmt.Printf("  cd %s\n", name)
	fmt.Println("  garudaku migrasi jalankan --pasokan")
	fmt.Println("  garudaku jalankan")
	fmt.Println("  Atau via Docker: docker compose up --build")
	fmt.Println("  Buka peramban di http://localhost:8080")
}

func runPackageManager(args []string) {
	mgr := packagemgr.NewManager()
	subcmd := args[0]

	switch subcmd {
	case "tambah":
		if len(args) < 2 {
			fmt.Println("Penggunaan: garudaku paket tambah <nama_paket>")
			os.Exit(1)
		}
		err := mgr.AddPackage(args[1])
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
	case "pasang":
		err := mgr.InstallPackages()
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
	case "perbarui":
		err := mgr.UpdatePackages()
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Perintah paket '%s' tidak dikenal.\n", subcmd)
		os.Exit(1)
	}
}

func runMakeScaffold(kind, name string) {
	targetPath, err := scaffold.MakeScaffold(kind, name)
	if err != nil {
		fmt.Printf("Gagal membuat perancah: %v\n", err)
		os.Exit(1)
	}
	cleanKind := strings.ToLower(strings.TrimSpace(kind))
	if cleanKind == "crud" || cleanKind == "resource" || cleanKind == "sumber" {
		fmt.Print(targetPath)
		return
	}
	fmt.Printf("Komponen [%s] '%s' berhasil dibuat di:\n  %s\n", kind, name, targetPath)
}

func runRoutes(target string) {
	routes, err := scaffold.InspectRoutes(target)
	if err != nil {
		fmt.Printf("Gagal memeriksa rute: %v\n", err)
		os.Exit(1)
	}
	scaffold.PrintRoutesTable(routes)
}

func runMigration(args []string) {
	subcmd := args[0]
	dbPath := ""
	for i := 1; i < len(args); i++ {
		if (args[i] == "-db" || args[i] == "--db") && i+1 < len(args) {
			dbPath = args[i+1]
			i++
		}
	}

	switch subcmd {
	case "buat", "make":
		if len(args) < 2 || strings.HasPrefix(args[1], "-") {
			fmt.Println("Penggunaan: garudaku migrasi buat <nama_migrasi>")
			os.Exit(1)
		}
		path, err := scaffold.CreateMigration(args[1])
		if err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Berkas migrasi berhasil dibuat di:\n  %s\n", path)

	case "jalankan", "up":
		targetFile := ""
		withSeeders := false
		for i := 1; i < len(args); i++ {
			arg := args[i]
			if arg == "--pasokan" || arg == "--seed" || arg == "-pasokan" || arg == "-seed" {
				withSeeders = true
			} else if (arg == "-db" || arg == "--db") && i+1 < len(args) {
				dbPath = args[i+1]
				i++
			} else if !strings.HasPrefix(arg, "-") && targetFile == "" {
				targetFile = arg
			}
		}
		if err := scaffold.RunMigrations(dbPath, targetFile, withSeeders); err != nil {
			fmt.Printf("Kesalahan migrasi: %v\n", err)
			os.Exit(1)
		}

	case "segar", "fresh":
		withSeeders := false
		for i := 1; i < len(args); i++ {
			arg := args[i]
			if arg == "--pasokan" || arg == "--seed" || arg == "-pasokan" || arg == "-seed" {
				withSeeders = true
			} else if (arg == "-db" || arg == "--db") && i+1 < len(args) {
				dbPath = args[i+1]
				i++
			}
		}
		if err := scaffold.FreshMigrations(dbPath, withSeeders); err != nil {
			fmt.Printf("Kesalahan migrasi segar: %v\n", err)
			os.Exit(1)
		}

	case "kembali", "putar_balik", "rollback", "down":
		if err := scaffold.RollbackMigration(dbPath); err != nil {
			fmt.Printf("Kesalahan migrasi: %v\n", err)
			os.Exit(1)
		}

	case "status":
		if err := scaffold.ShowMigrationStatus(dbPath); err != nil {
			fmt.Printf("Kesalahan: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Printf("Perintah migrasi '%s' tidak dikenal. Pilihan: buat, jalankan, kembali, status\n", subcmd)
		os.Exit(1)
	}
}

func runWatch(targetFile string, cliArgs []string) {
	entryFile, err := resolveEntryPoint(targetFile)
	if err != nil {
		fmt.Printf("Kesalahan: %v\n", err)
		os.Exit(1)
	}
	if err := scaffold.WatchAndRun(entryFile, cliArgs); err != nil {
		fmt.Printf("Kesalahan mode pantau: %v\n", err)
		os.Exit(1)
	}
}

func loadEnvFile() {
	content, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if eqIdx := strings.Index(trimmed, "="); eqIdx > 0 {
			k := strings.TrimSpace(trimmed[:eqIdx])
			v := strings.TrimSpace(trimmed[eqIdx+1:])
			if len(v) >= 2 && ((strings.HasPrefix(v, `"`) && strings.HasSuffix(v, `"`)) || (strings.HasPrefix(v, `'`) && strings.HasSuffix(v, `'`))) {
				v = v[1 : len(v)-1]
			}
			_ = os.Setenv(k, v)
		}
	}
}

func runExecute(filePath string) {
	loadEnvFile()
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(program)

	if reporter.HasErrors() {
		fmt.Println("Kesalahan semantik:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	ev := evaluator.NewEvaluator(os.Stdout)
	env := evaluator.NewEnvironment()
	ev.Eval(program, env)
}

func runBuild(filePath, outputPath, targetPlatform string, optLevel int) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Gagal membangun biner karena kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(program)

	if reporter.HasErrors() {
		fmt.Println("Gagal membangun biner karena kesalahan semantik:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	if optLevel > 0 {
		opt := optimizer.NewOptimizer(optLevel)
		program = opt.OptimizeProgram(program)
		fmt.Printf("Optimasi AST (Level -O%d) berhasil diterapkan.\n", optLevel)
	}

	if targetPlatform == "go" || targetPlatform == "go-src" {
		emitOnly := targetPlatform == "go-src"
		if outputPath == "" {
			base := strings.TrimSuffix(filePath, filepath.Ext(filePath))
			if emitOnly {
				outputPath = base + ".go"
			} else if runtime.GOOS == "windows" {
				outputPath = base + "_go.exe"
			} else {
				outputPath = base + "_go"
			}
		}
		if err := codegen.BuildGoBinary(program, outputPath, emitOnly, filepath.Dir(filePath)); err != nil {
			fmt.Printf("Gagal membangun target Go: %v\n", err)
			os.Exit(1)
		}
		info, _ := os.Stat(outputPath)
		sizeKB := int64(0)
		if info != nil {
			sizeKB = info.Size() / 1024
		}
		fmt.Printf("Berhasil mengompilasi target Go ke: %s (%d KB)\n", outputPath, sizeKB)
		return
	}

	if runCrossPlatformBuild(program, filePath, outputPath, targetPlatform) {
		return
	}
	targetPlatform = resolveDesktopTarget(targetPlatform)

	platform := codegen.PlatformWindows
	ext := ".exe"
	if targetPlatform == "linux-arm64" || targetPlatform == "arm64" {
		platform = codegen.PlatformLinuxARM64
		ext = "_arm64"
	} else if targetPlatform == "linux" {
		platform = codegen.PlatformLinux
		ext = ""
	} else if targetPlatform == "wasm" || targetPlatform == "wasm32" {
		platform = codegen.PlatformWasm
		ext = ".wasm"
	}

	if outputPath == "" {
		baseName := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
		outputPath = filepath.Join("dist", baseName+ext)
	}

	builder := codegen.NewNativeBuilder(platform)
	err = builder.Build(program, outputPath)
	if err != nil {
		fmt.Printf("Kesalahan saat membangun binary: %v\n", err)
		os.Exit(1)
	}

	if platform == codegen.PlatformWasm {
		htmlPath := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".html"
		fmt.Printf("Kompilasi WebAssembly berhasil!\n- Biner Wasm: '%s'\n- Pelari HTML: '%s'\n", outputPath, htmlPath)
	} else {
		fmt.Printf("Kompilasi native [%s] berhasil! Berkas keluaran: '%s'\n", platform, outputPath)
	}
}

func runBenchmark(filePath string, iterations int) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Gagal benchmark karena kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(program)

	if reporter.HasErrors() {
		fmt.Println("Gagal benchmark karena kesalahan semantik:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	opt := optimizer.NewOptimizer(2)
	program = opt.OptimizeProgram(program)

	if iterations <= 0 {
		iterations = 500
	}

	fmt.Println("============================================================")
	fmt.Println("GARUDAKU PENGUKUR PERFORMA (BENCHMARK)")
	fmt.Println("============================================================")
	fmt.Printf("Target       : %s\n", filePath)
	fmt.Printf("Iterasi      : %d siklus\n", iterations)

	// Lakukan warm-up 1 kali eksekusi
	devNull := &bytes.Buffer{}
	warmupEv := evaluator.NewEvaluator(devNull)
	warmupEnv := evaluator.NewEnvironment()
	warmupEv.Eval(program, warmupEnv)

	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)
	startTime := time.Now()

	for i := 0; i < iterations; i++ {
		ev := evaluator.NewEvaluator(devNull)
		env := evaluator.NewEnvironment()
		ev.Eval(program, env)
	}

	elapsed := time.Since(startTime)
	runtime.ReadMemStats(&m2)

	totalNs := elapsed.Nanoseconds()
	avgNsOp := totalNs / int64(iterations)
	opsPerSec := float64(iterations) / elapsed.Seconds()
	bytesAllocPerOp := (m2.TotalAlloc - m1.TotalAlloc) / uint64(iterations)

	fmt.Printf("Total Waktu  : %v\n", elapsed)
	fmt.Printf("Rata-rata    : %d ns/op\n", avgNsOp)
	fmt.Printf("Throughput   : %.0f ops/detik\n", opsPerSec)
	fmt.Printf("Alokasi RAM  : %d B/op\n", bytesAllocPerOp)
	fmt.Println("STATUS       : SUKSES SELESAI")
	fmt.Println("============================================================")
}

func runDocgen(target, outDir string) {
	gen := docgen.NewGenerator()

	info, err := os.Stat(target)
	if err != nil {
		fmt.Printf("Kesalahan: Jalur '%s' tidak ditemukan: %v\n", target, err)
		os.Exit(1)
	}

	if !info.IsDir() {
		err := gen.ExtractFile(target)
		if err != nil {
			fmt.Printf("Gagal mengekstrak dokumentasi '%s': %v\n", target, err)
			os.Exit(1)
		}
	} else {
		_ = filepath.Walk(target, func(path string, f os.FileInfo, err error) error {
			if err != nil || f.IsDir() {
				return nil
			}
			if strings.HasSuffix(path, ".gku") && !strings.HasSuffix(path, "_uji.gku") && !strings.HasSuffix(path, "_test.gku") {
				_ = gen.ExtractFile(path)
			}
			return nil
		})
	}

	htmlContent := gen.GenerateHTML("Dokumentasi Kode Sumber Garudaku")
	_ = os.MkdirAll(outDir, 0755)
	outPath := filepath.Join(outDir, "index.html")
	err = os.WriteFile(outPath, []byte(htmlContent), 0644)
	if err != nil {
		fmt.Printf("Gagal menulis dokumentasi ke '%s': %v\n", outPath, err)
		os.Exit(1)
	}

	fmt.Printf("Dokumentasi HTML berhasil disusun! Silakan buka '%s' di peramban web.\n", outPath)
}

func runLinter(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Penelaahan kode dihentikan karena terdapat kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	l := linter.NewLinter()
	issues := l.LintProgram(program)

	if len(issues) == 0 {
		fmt.Printf("Penelaahan kode bersih: '%s' mematuhi seluruh standar kualitas Garudaku.\n", filePath)
		return
	}

	fmt.Printf("=== Hasil Penelaahan Kode (Linter): %s ===\n", filePath)
	for _, issue := range issues {
		fmt.Println(issue.String())
	}
	fmt.Printf("\nTotal temuan: %d isu kualitas kode.\n", len(issues))
}

func runTests(targetPath string) {
	var testFiles []string

	info, err := os.Stat(targetPath)
	if err != nil {
		fmt.Printf("Kesalahan: Jalur '%s' tidak ditemukan: %v\n", targetPath, err)
		os.Exit(1)
	}

	if !info.IsDir() {
		testFiles = append(testFiles, targetPath)
	} else {
		_ = filepath.Walk(targetPath, func(path string, f os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if !f.IsDir() {
				base := filepath.Base(path)
				if strings.HasSuffix(base, "_uji.gku") || strings.HasSuffix(base, "_test.gku") {
					testFiles = append(testFiles, path)
				}
			}
			return nil
		})
	}

	if len(testFiles) == 0 {
		fmt.Printf("Tidak ditemukan berkas pengujian (*_uji.gku / *_test.gku) di '%s'.\n", targetPath)
		return
	}

	fmt.Println("============================================================")
	fmt.Println("GARUDAKU PENGUJI (TEST RUNNER)")
	fmt.Println("============================================================")

	passCount := 0
	failCount := 0
	totalAssertions := 0
	startTime := time.Now()

	for _, file := range testFiles {
		fileStart := time.Now()
		content, err := os.ReadFile(file)
		if err != nil {
			fmt.Printf("[GAGAL] %s\n        Gagal membaca berkas: %v\n", file, err)
			failCount++
			continue
		}

		source := string(content)
		reporter := diagnostics.NewReporter(file, source)
		lex := lexer.NewLexer(file, source, reporter)
		p := parser.NewParser(lex, reporter)
		program := p.ParseProgram()

		if reporter.HasErrors() {
			fmt.Printf("[GAGAL] %s\n        Kesalahan sintaks:\n%s\n", file, reporter.FormatAll())
			failCount++
			continue
		}

		analyzer := semantic.NewAnalyzer(reporter)
		analyzer.Analyze(program)

		if reporter.HasErrors() {
			fmt.Printf("[GAGAL] %s\n        Kesalahan semantik:\n%s\n", file, reporter.FormatAll())
			failCount++
			continue
		}

		var testOut bytes.Buffer
		ev := evaluator.NewEvaluator(&testOut)
		env := evaluator.NewEnvironment()
		ev.Eval(program, env)

		elapsed := time.Since(fileStart)
		totalAssertions += ev.AssertCount

		if ev.LastError != nil {
			fmt.Printf("[GAGAL] %s (%v)\n        %s\n", file, elapsed.Round(time.Millisecond), ev.LastError.Message)
			failCount++
		} else {
			fmt.Printf("[LULUS] %s (%d penegasan, %v)\n", file, ev.AssertCount, elapsed.Round(time.Millisecond))
			passCount++
		}
	}

	totalDuration := time.Since(startTime)
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("Hasil Pengujian: %d Lulus, %d Gagal, %d Total Berkas (%d Penegasan)\n",
		passCount, failCount, len(testFiles), totalAssertions)
	fmt.Printf("Total Waktu    : %v\n", totalDuration.Round(time.Millisecond))

	if failCount > 0 {
		fmt.Println("STATUS         : PENGUJIAN GAGAL!")
		os.Exit(1)
	} else {
		fmt.Println("STATUS         : SEMUA PENGUJIAN LULUS DENGAN SUKSES!")
	}
}

func runIR(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Gagal menghasilkan IR karena kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(program)

	if reporter.HasErrors() {
		fmt.Println("Gagal menghasilkan IR karena kesalahan semantik:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	irGen := ir.NewGenerator()
	instructions := irGen.Generate(program)

	fmt.Printf("=== Intermediate Representation (IR): %s ===\n\n", filePath)
	fmt.Print(ir.FormatIR(instructions))
}

func runTokens(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)

	fmt.Printf("=== Pemindaian Token: %s ===\n", filePath)
	fmt.Printf("%-18s %-15s %s\n", "POSISI", "JENIS TOKEN", "LEKSEM")
	fmt.Println("------------------------------------------------------------")

	for {
		tok := lex.NextToken()
		fmt.Printf("%-18s %-15s %q\n", tok.Position.String(), tok.Type.String(), tok.Lexeme)
		if tok.Type == token.EOF {
			break
		}
	}

	if reporter.HasErrors() {
		fmt.Println("\nDiagnostik Kesalahan:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}
}

func runAST(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Gagal membentuk AST karena kesalahan sintaks:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	fmt.Printf("=== Pohon Sintaksis Abstrak (AST): %s ===\n", filePath)
	fmt.Printf("Total pernyataan tingkat teratas: %d\n\n", len(program.Pernyataan))
	for i, stmt := range program.Pernyataan {
		fmt.Printf("[%02d] %s (Tipe Node: %T)\n", i+1, stmt.String(), stmt)
	}
}

func runCheck(filePath string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca berkas '%s': %v\n", filePath, err)
		os.Exit(1)
	}

	source := string(content)
	reporter := diagnostics.NewReporter(filePath, source)
	lex := lexer.NewLexer(filePath, source, reporter)
	p := parser.NewParser(lex, reporter)
	program := p.ParseProgram()

	if reporter.HasErrors() {
		fmt.Println("Pemeriksaan sintaks gagal dengan kesalahan berikut:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(program)

	if reporter.HasErrors() {
		fmt.Println("Pemeriksaan semantik & tipe data gagal dengan kesalahan berikut:")
		fmt.Print(reporter.FormatAll())
		os.Exit(1)
	}

	fmt.Printf("Pemeriksaan kompilasi berhasil: '%s' valid, aman, dan siap dikompilasi ke Native.\n", filePath)
}

func runAudit(target string) {
	fmt.Println("============================================================")
	fmt.Println("GARUDAKU AUDIT KEAMANAN KODE & DEPENDENSI (SECURITY AUDIT)")
	fmt.Println("============================================================")
	fmt.Printf("Target : %s\n\n", target)

	auditor := security.NewSecurityAuditor()
	err := auditor.AuditPath(target)
	if err != nil {
		fmt.Printf("Kesalahan saat menjalankan audit: %v\n", err)
		os.Exit(1)
	}

	criticalCount := 0
	warningCount := 0
	infoCount := 0

	for _, f := range auditor.Findings {
		fmt.Println(f.String())
		switch f.Level {
		case security.LevelKritis:
			criticalCount++
		case security.LevelPeringatan:
			warningCount++
		case security.LevelInformasi:
			infoCount++
		}
	}

	if len(auditor.Findings) == 0 {
		fmt.Println("[AMAN] Tidak ditemukan potensi celah keamanan atau dependensi rentan.")
	}

	fmt.Println("------------------------------------------------------------")
	fmt.Printf("Ringkasan: %d Kritis, %d Peringatan, %d Informasi.\n", criticalCount, warningCount, infoCount)
	if criticalCount > 0 {
		fmt.Println("STATUS   : DITEMUKAN KERENTANAN KRITIS!")
	} else {
		fmt.Println("STATUS   : AUDIT SELESAI DENGAN AMAN")
	}
	fmt.Println("============================================================")
}

// resolveEntryPoint mencari berkas titik masuk secara otomatis jika pengguna berada di direktori proyek.
func resolveEntryPoint(specified string) (string, error) {
	if specified != "" && specified != "." {
		if fi, err := os.Stat(specified); err == nil {
			if !fi.IsDir() {
				return specified, nil
			}
			return findEntryInDir(specified)
		}
		return specified, nil
	}
	return findEntryInDir(".")
}

func findEntryInDir(dir string) (string, error) {
	// 1. Cek paket.json untuk properti 'titik_masuk'
	manifestPath := filepath.Join(dir, "paket.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		var manifest struct {
			TitikMasuk string `json:"titik_masuk"`
		}
		if err := json.Unmarshal(data, &manifest); err == nil && manifest.TitikMasuk != "" {
			entry := filepath.Join(dir, manifest.TitikMasuk)
			if _, err := os.Stat(entry); err == nil {
				return entry, nil
			}
		}
	}

	// 2. Cek lokasi titik masuk kanonikal proyek
	candidates := []string{
		filepath.Join(dir, "sumber", "utama.gku"),
		filepath.Join(dir, "sumber", "main.gku"),
		filepath.Join(dir, "utama.gku"),
		filepath.Join(dir, "main.gku"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}

	// 3. Jika hanya terdapat 1 berkas .gku dalam direktori ini
	entries, err := os.ReadDir(dir)
	if err == nil {
		var gkuFiles []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".gku") {
				gkuFiles = append(gkuFiles, filepath.Join(dir, e.Name()))
			}
		}
		if len(gkuFiles) == 1 {
			return gkuFiles[0], nil
		}
	}

	return "", fmt.Errorf("berkas titik masuk tidak ditemukan di '%s'. Pastikan Anda berada di direktori proyek dengan 'paket.json' atau cantumkan berkas: garudaku jalankan <berkas.gku>", dir)
}
