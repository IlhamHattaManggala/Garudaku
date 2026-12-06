package packagemgr

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewProjectCreation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "garudaku_proj_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	projectName := filepath.Join(tempDir, "tes_aplikasi")
	mgr := NewManager()

	err = mgr.NewProject(projectName)
	if err != nil {
		t.Fatalf("NewProject gagal: %v", err)
	}

	// Periksa keberadaan berkas paket.json
	manifestPath := filepath.Join(projectName, "paket.json")
	if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
		t.Fatalf("berkas paket.json tidak ditemukan di %s", manifestPath)
	}

	// Periksa keberadaan utama.gku di root
	entryPath := filepath.Join(projectName, "utama.gku")
	if _, err := os.Stat(entryPath); os.IsNotExist(err) {
		t.Fatalf("berkas utama.gku tidak ditemukan di %s", entryPath)
	}

	// Periksa README.md
	readmePath := filepath.Join(projectName, "README.md")
	if _, err := os.Stat(readmePath); os.IsNotExist(err) {
		t.Fatalf("berkas README.md tidak ditemukan di %s", readmePath)
	}

	// Periksa berkas migrasi bawaan ala Laravel
	for _, mig := range []string{
		"0001_01_01_000001_buat_tabel_pengguna.gku",
		"0001_01_01_000002_buat_tabel_reset_sandi.gku",
		"0001_01_01_000003_buat_tabel_cache.gku",
		"0001_01_01_000004_buat_tabel_pengaturan.gku",
	} {
		migPath := filepath.Join(projectName, "migrasi", mig)
		if _, err := os.Stat(migPath); os.IsNotExist(err) {
			t.Fatalf("berkas migrasi bawaan tidak ditemukan di %s", migPath)
		}
	}
}

