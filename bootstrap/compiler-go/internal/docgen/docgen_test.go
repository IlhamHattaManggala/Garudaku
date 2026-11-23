package docgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocgenExtraction(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "uji_dok.gku")

	src := `// Berkas contoh untuk pengujian generator dokumentasi

/// Fungsi menjumlahkan dua bilangan
fungsi tambah(a: Bilangan, b: Bilangan): Bilangan {
	kembalikan a + b
}

/// Kelas entitas Pengguna sistem
kelas Pengguna {
	tetapkan nama: Teks

	bangun(nama_awal: Teks) {
		ini.nama = nama_awal
	}

	/// Mendapatkan nama pengguna saat ini
	fungsi dapatkan_nama(): Teks {
		kembalikan ini.nama
	}
}
`
	err := os.WriteFile(testFile, []byte(src), 0644)
	if err != nil {
		t.Fatalf("Gagal menulis berkas uji: %v", err)
	}

	g := NewGenerator()
	err = g.ExtractFile(testFile)
	if err != nil {
		t.Fatalf("Gagal ekstrak berkas: %v", err)
	}

	if len(g.Files) != 1 {
		t.Fatalf("Jumlah berkas hasil ekstrak salah: %d", len(g.Files))
	}

	htmlOut := g.GenerateHTML("Uji Dok")
	if !strings.Contains(htmlOut, "fungsi tambah") {
		t.Fatalf("HTML tidak memuat 'fungsi tambah'")
	}
	if !strings.Contains(htmlOut, "kelas Pengguna") {
		t.Fatalf("HTML tidak memuat 'kelas Pengguna'")
	}
}
