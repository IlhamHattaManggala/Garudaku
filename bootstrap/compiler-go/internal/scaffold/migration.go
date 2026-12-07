package scaffold

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/evaluator"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/semantic"
	"garudaku/bootstrap/internal/stdlib"
)

// MigrationStatus merepresentasikan status satu berkas migrasi basis data.
type MigrationStatus struct {
	FileName  string
	AppliedAt string
	Status    string
}

// GetDefaultDBPath menentukan jalur berkas basis data SQLite bawaan.
func GetDefaultDBPath() string {
	if data, err := os.ReadFile("paket.json"); err == nil {
		var manifest map[string]interface{}
		if jsonErr := json.Unmarshal(data, &manifest); jsonErr == nil {
			if db, ok := manifest["basis_data"].(string); ok && strings.TrimSpace(db) != "" {
				return db
			}
		}
	}
	return "aplikasi.db"
}

func ensureMigrationTable(dbPath string) error {
	handle, err := stdlib.OpenSQL(dbPath)
	if err != nil {
		return fmt.Errorf("gagal membuka basis data '%s': %w", dbPath, err)
	}
	defer stdlib.CloseSQL(handle)

	_, err = stdlib.ExecuteSQL(handle, "CREATE TABLE IF NOT EXISTS _migrasi (nama, diterapkan_pada)")
	if err != nil {
		return fmt.Errorf("gagal memastikan tabel _migrasi: %w", err)
	}
	return nil
}

// GetMigrationDir mengembalikan jalur direktori migrasi (prioritas sumber/migrasi lalu migrasi).
func GetMigrationDir() string {
	candidates := []string{
		filepath.Join("sumber", "migrasi"),
		"migrasi",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	if fi, err := os.Stat("sumber"); err == nil && fi.IsDir() {
		return filepath.Join("sumber", "migrasi")
	}
	return "migrasi"
}

// GetSeederDir mengembalikan jalur direktori pasokan data (prioritas sumber/pasokan, pasokan, sumber/bibit, bibit).
func GetSeederDir() string {
	candidates := []string{
		filepath.Join("sumber", "pasokan"),
		"pasokan",
		filepath.Join("sumber", "bibit"),
		"bibit",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	if fi, err := os.Stat("sumber"); err == nil && fi.IsDir() {
		return filepath.Join("sumber", "pasokan")
	}
	return "pasokan"
}

func getMigrationFiles() ([]string, error) {
	migDir := GetMigrationDir()
	if fi, err := os.Stat(migDir); err != nil || !fi.IsDir() {
		return []string{}, nil
	}

	entries, err := os.ReadDir(migDir)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca direktori '%s': %w", migDir, err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".gku") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files, nil
}

func getAppliedMigrations(dbPath string) (map[string]string, error) {
	if err := ensureMigrationTable(dbPath); err != nil {
		return nil, err
	}

	handle, err := stdlib.OpenSQL(dbPath)
	if err != nil {
		return nil, err
	}
	defer stdlib.CloseSQL(handle)

	rows, err := stdlib.QuerySQL(handle, "SELECT nama, diterapkan_pada FROM _migrasi ORDER BY nama ASC")
	if err != nil {
		return nil, err
	}

	applied := make(map[string]string)
	for _, r := range rows {
		n := fmt.Sprint(r["nama"])
		t := fmt.Sprint(r["diterapkan_pada"])
		applied[n] = t
	}
	return applied, nil
}

// ShowMigrationStatus menampilkan status seluruh berkas migrasi dalam bentuk tabel.
func ShowMigrationStatus(dbPath string) error {
	if dbPath == "" {
		dbPath = GetDefaultDBPath()
	}

	allFiles, err := getMigrationFiles()
	if err != nil {
		return err
	}

	applied, err := getAppliedMigrations(dbPath)
	if err != nil {
		return err
	}

	fmt.Println("================================================================================")
	fmt.Printf("STATUS MIGRASI BASIS DATA (TARGET: %s)\n", dbPath)
	fmt.Println("================================================================================")

	if len(allFiles) == 0 {
		fmt.Println("Direktori 'migrasi/' belum dibuat atau belum ada berkas migrasi (*.gku).")
		fmt.Println("Gunakan: garudaku migrasi buat <nama_migrasi>")
		return nil
	}

	var statuses []MigrationStatus
	for _, f := range allFiles {
		if appliedAt, ok := applied[f]; ok {
			statuses = append(statuses, MigrationStatus{
				FileName:  f,
				AppliedAt: appliedAt,
				Status:    "DITERAPKAN",
			})
		} else {
			statuses = append(statuses, MigrationStatus{
				FileName:  f,
				AppliedAt: "-",
				Status:    "TERTUNDA",
			})
		}
	}

	maxNameLen := 20
	maxTimeLen := 19
	maxStatusLen := 10

	for _, s := range statuses {
		if len(s.FileName) > maxNameLen {
			maxNameLen = len(s.FileName)
		}
		if len(s.AppliedAt) > maxTimeLen {
			maxTimeLen = len(s.AppliedAt)
		}
		if len(s.Status) > maxStatusLen {
			maxStatusLen = len(s.Status)
		}
	}

	lineSep := fmt.Sprintf("+-%s-+-%s-+-%s-+",
		strings.Repeat("-", maxNameLen),
		strings.Repeat("-", maxTimeLen),
		strings.Repeat("-", maxStatusLen),
	)

	fmt.Println(lineSep)
	fmt.Printf("| %-*s | %-*s | %-*s |\n",
		maxNameLen, "NAMA BERKAS MIGRASI",
		maxTimeLen, "DITERAPKAN PADA",
		maxStatusLen, "STATUS",
	)
	fmt.Println(lineSep)

	for _, s := range statuses {
		fmt.Printf("| %-*s | %-*s | %-*s |\n",
			maxNameLen, s.FileName,
			maxTimeLen, s.AppliedAt,
			maxStatusLen, s.Status,
		)
	}
	fmt.Println(lineSep)
	fmt.Printf("Total: %d berkas migrasi.\n", len(statuses))
	return nil
}

// RunMigrations menjalankan migrasi (seluruh tertunda atau satu berkas spesifik).
func RunMigrations(dbPath string, targetFile string, withSeeders bool) error {
	if dbPath == "" {
		dbPath = GetDefaultDBPath()
	}

	allFiles, err := getMigrationFiles()
	if err != nil {
		return err
	}
	if len(allFiles) == 0 {
		fmt.Println("Tidak ada berkas migrasi yang ditemukan di direktori 'migrasi/'.")
		fmt.Println("Gunakan: garudaku buat:migrasi <nama_migrasi>")
		return nil
	}

	applied, err := getAppliedMigrations(dbPath)
	if err != nil {
		return err
	}

	var toRun []string
	if targetFile != "" {
		cleanTarget := strings.TrimSpace(targetFile)
		found := ""
		for _, f := range allFiles {
			if f == cleanTarget || strings.TrimSuffix(f, ".gku") == cleanTarget || strings.HasSuffix(f, "_"+cleanTarget+".gku") || strings.HasSuffix(f, cleanTarget+".gku") || strings.Contains(f, cleanTarget) {
				found = f
				break
			}
		}
		if found == "" {
			return fmt.Errorf("berkas migrasi '%s' tidak ditemukan di direktori 'migrasi/'", targetFile)
		}
		toRun = append(toRun, found)
	} else {
		for _, f := range allFiles {
			if _, ok := applied[f]; !ok {
				toRun = append(toRun, f)
			}
		}
	}

	if len(toRun) == 0 {
		fmt.Println("Semua migrasi sudah diterapkan. Basis data telah mutakhir.")
		if withSeeders {
			fmt.Println()
			return RunSeeders(dbPath, "")
		}
		return nil
	}

	fmt.Println("================================================================================")
	fmt.Printf("MENJALANKAN MIGRASI BASIS DATA (TARGET: %s)\n", dbPath)
	fmt.Println("================================================================================")

	migDir := GetMigrationDir()
	for _, f := range toRun {
		filePath := filepath.Join(migDir, f)
		contentBytes, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("gagal membaca berkas migrasi '%s': %w", filePath, err)
		}

		runnerCode := string(contentBytes) + fmt.Sprintf("\n\ntetapkan __db = sql.buka(\"%s\")\nnaik(__db)\nsql.tutup(__db)\n", dbPath)

		rep := diagnostics.NewReporter(filePath, runnerCode)
		lex := lexer.NewLexer(filePath, runnerCode, rep)
		p := parser.NewParser(lex, rep)
		prog := p.ParseProgram()
		if rep.HasErrors() {
			return fmt.Errorf("kesalahan sintaks pada migrasi '%s':\n%s", f, rep.FormatAll())
		}

		ana := semantic.NewAnalyzer(rep)
		ana.Analyze(prog)
		if rep.HasErrors() {
			return fmt.Errorf("kesalahan semantik pada migrasi '%s':\n%s", f, rep.FormatAll())
		}

		ev := evaluator.NewEvaluator(os.Stdout)
		env := evaluator.NewEnvironment()
		ev.Eval(prog, env)

		// Catat ke tabel _migrasi jika belum dicatat
		if _, alreadyApplied := applied[f]; !alreadyApplied {
			nowStr := time.Now().Format("2006-01-02 15:04:05")
			mHandle, err := stdlib.OpenSQL(dbPath)
			if err != nil {
				return fmt.Errorf("gagal mencatat migrasi '%s': %w", f, err)
			}
			_, _ = stdlib.ExecuteSQL(mHandle, "INSERT INTO _migrasi (nama, diterapkan_pada) VALUES (?, ?)", f, nowStr)
			stdlib.CloseSQL(mHandle)
		}

		fmt.Printf("[LULUS] Berhasil menerapkan migrasi: %s\n", f)
	}

	fmt.Println("================================================================================")
	fmt.Printf("Migrasi basis data berhasil dijalankan (%d berkas)!\n", len(toRun))

	if withSeeders {
		fmt.Println()
		return RunSeeders(dbPath, "")
	}

	return nil
}

// FreshMigrations mereset basis data lalu menjalankan ulang seluruh migrasi dari awal.
func FreshMigrations(dbPath string, withSeeders bool) error {
	if dbPath == "" {
		dbPath = GetDefaultDBPath()
	}
	if _, err := os.Stat(dbPath); err == nil {
		if rmErr := os.Remove(dbPath); rmErr != nil {
			return fmt.Errorf("gagal menghapus basis data '%s': %w", dbPath, rmErr)
		}
		fmt.Printf("Basis data '%s' berhasil direset.\n", dbPath)
	}
	return RunMigrations(dbPath, "", withSeeders)
}

// RollbackMigration memutar balik (rollback) satu migrasi terakhir yang telah diterapkan.
func RollbackMigration(dbPath string) error {
	if dbPath == "" {
		dbPath = GetDefaultDBPath()
	}

	if err := ensureMigrationTable(dbPath); err != nil {
		return err
	}

	mHandle, err := stdlib.OpenSQL(dbPath)
	if err != nil {
		return err
	}

	rows, err := stdlib.QuerySQL(mHandle, "SELECT nama FROM _migrasi ORDER BY nama DESC")
	stdlib.CloseSQL(mHandle)
	if err != nil {
		return err
	}

	if len(rows) == 0 {
		fmt.Println("Tidak ada migrasi yang dapat diputar balik (tabel migrasi kosong).")
		return nil
	}

	lastFile := fmt.Sprint(rows[0]["nama"])
	filePath := filepath.Join(GetMigrationDir(), lastFile)

	contentBytes, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("gagal membaca berkas migrasi '%s': %w", filePath, err)
	}

	runnerCode := string(contentBytes) + fmt.Sprintf("\n\ntetapkan __db = sql.buka(\"%s\")\nturun(__db)\nsql.tutup(__db)\n", dbPath)

	rep := diagnostics.NewReporter(filePath, runnerCode)
	lex := lexer.NewLexer(filePath, runnerCode, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()
	if rep.HasErrors() {
		return fmt.Errorf("kesalahan sintaks pada migrasi '%s':\n%s", lastFile, rep.FormatAll())
	}

	ana := semantic.NewAnalyzer(rep)
	ana.Analyze(prog)
	if rep.HasErrors() {
		return fmt.Errorf("kesalahan semantik pada migrasi '%s':\n%s", lastFile, rep.FormatAll())
	}

	fmt.Println("================================================================================")
	fmt.Printf("MEMUTAR BALIK MIGRASI: %s (TARGET: %s)\n", lastFile, dbPath)
	fmt.Println("================================================================================")

	ev := evaluator.NewEvaluator(os.Stdout)
	env := evaluator.NewEnvironment()
	ev.Eval(prog, env)

	// Hapus catatan dari _migrasi
	mHandle, err = stdlib.OpenSQL(dbPath)
	if err != nil {
		return fmt.Errorf("gagal menghapus catatan migrasi: %w", err)
	}
	_, err = stdlib.ExecuteSQL(mHandle, "DELETE FROM _migrasi WHERE nama = ?", lastFile)
	stdlib.CloseSQL(mHandle)
	if err != nil {
		return fmt.Errorf("gagal memperbarui tabel _migrasi: %w", err)
	}

	fmt.Printf("[LULUS] Migrasi '%s' berhasil diputar balik (rollback).\n", lastFile)
	return nil
}

// RunSeeders mengeksekusi berkas pasokan data awal (seluruhnya atau satu berkas spesifik).
func RunSeeders(dbPath string, targetFile string) error {
	if dbPath == "" {
		dbPath = GetDefaultDBPath()
	}

	pasokanDir := GetSeederDir()
	if fi, err := os.Stat(pasokanDir); err != nil || !fi.IsDir() {
		fmt.Printf("Direktori '%s/' belum dibuat atau belum ada berkas pasokan data (*.gku).\n", pasokanDir)
		fmt.Println("Gunakan: garudaku buat:pasokan <nama>")
		return nil
	}

	entries, err := os.ReadDir(pasokanDir)
	if err != nil {
		return fmt.Errorf("gagal membaca direktori '%s': %w", pasokanDir, err)
	}

	var allFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".gku") {
			allFiles = append(allFiles, e.Name())
		}
	}
	sort.Strings(allFiles)

	if len(allFiles) == 0 {
		fmt.Printf("Tidak ada berkas pasokan data (*.gku) di direktori '%s/'.\n", pasokanDir)
		return nil
	}

	var toRun []string
	if targetFile != "" {
		cleanTarget := strings.TrimSpace(targetFile)
		found := ""
		for _, f := range allFiles {
			if f == cleanTarget || strings.TrimSuffix(f, ".gku") == cleanTarget || strings.Contains(f, cleanTarget) {
				found = f
				break
			}
		}
		if found == "" {
			return fmt.Errorf("berkas pasokan '%s' tidak ditemukan di direktori '%s/'", targetFile, pasokanDir)
		}
		toRun = append(toRun, found)
	} else {
		toRun = allFiles
	}

	fmt.Println("================================================================================")
	fmt.Printf("MEMASOK DATA AWAL BASIS DATA (TARGET: %s)\n", dbPath)
	fmt.Println("================================================================================")

	for _, f := range toRun {
		filePath := filepath.Join(pasokanDir, f)
		contentBytes, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("gagal membaca berkas pasokan '%s': %w", filePath, err)
		}

		rawContent := string(contentBytes)
		runnerFn := "pasokan"
		if !strings.Contains(rawContent, "fungsi pasokan(") && strings.Contains(rawContent, "fungsi bibit(") {
			runnerFn = "bibit"
		}

		runnerCode := rawContent + fmt.Sprintf("\n\ntetapkan __db = sql.buka(\"%s\")\n%s(__db)\nsql.tutup(__db)\n", dbPath, runnerFn)

		rep := diagnostics.NewReporter(filePath, runnerCode)
		lex := lexer.NewLexer(filePath, runnerCode, rep)
		p := parser.NewParser(lex, rep)
		prog := p.ParseProgram()
		if rep.HasErrors() {
			return fmt.Errorf("kesalahan sintaks pada pasokan '%s':\n%s", f, rep.FormatAll())
		}

		ana := semantic.NewAnalyzer(rep)
		ana.Analyze(prog)
		if rep.HasErrors() {
			return fmt.Errorf("kesalahan semantik pada pasokan '%s':\n%s", f, rep.FormatAll())
		}

		ev := evaluator.NewEvaluator(os.Stdout)
		env := evaluator.NewEnvironment()
		ev.Eval(prog, env)

		fmt.Printf("[LULUS] Berhasil memasok data: %s\n", f)
	}

	fmt.Println("================================================================================")
	fmt.Printf("Seluruh %d berkas pasokan data berhasil dijalankan dengan sukses!\n", len(toRun))
	return nil
}

