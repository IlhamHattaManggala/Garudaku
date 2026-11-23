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

	// Periksa keberadaan sumber/utama.gku
	entryPath := filepath.Join(projectName, "sumber", "utama.gku")
	if _, err := os.Stat(entryPath); os.IsNotExist(err) {
		t.Fatalf("berkas sumber/utama.gku tidak ditemukan di %s", entryPath)
	}

	// Periksa README.md
	readmePath := filepath.Join(projectName, "README.md")
	if _, err := os.Stat(readmePath); os.IsNotExist(err) {
		t.Fatalf("berkas README.md tidak ditemukan di %s", readmePath)
	}
}

