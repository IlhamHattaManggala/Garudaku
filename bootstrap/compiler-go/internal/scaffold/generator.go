package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MakeScaffold membuat cetak biru berkas kode (pengendali, model, middleware, migrasi).
func MakeScaffold(kind, name string) (string, error) {
	kindClean := strings.ToLower(strings.TrimSpace(kind))
	nameClean := strings.TrimSpace(name)

	if nameClean == "" {
		return "", fmt.Errorf("nama komponen tidak boleh kosong")
	}

	switch kindClean {
	case "crud", "resource", "sumber":
		return makeCRUD(nameClean)
	case "kendali":
		return makeKendali(nameClean)
	case "pengendali", "controller":
		return makeController(nameClean)
	case "model":
		return makeModel(nameClean)
	case "layanan", "service":
		return makeLayanan(nameClean)
	case "gerbang":
		return makeGerbang(nameClean)
	case "middleware", "perantara":
		return makeMiddleware(nameClean)
	case "migrasi", "migration":
		return CreateMigration(nameClean)
	case "pasokan":
		return makePasokan(nameClean)
	case "bibit", "seeder":
		return makeSeeder(nameClean)
	case "docker", "kontainer":
		return makeDocker(nameClean)
	default:
		return "", fmt.Errorf("jenis perancah '%s' tidak didukung. Pilihan: model, kendali, pasokan, layanan, gerbang, migrasi, docker", kind)
	}
}

func getSourceDir() string {
	if fi, err := os.Stat("sumber"); err == nil && fi.IsDir() {
		return "sumber"
	}
	return "sumber"
}

func makeController(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "pengendali")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	titleName := strings.Title(name)
	lowerName := strings.ToLower(name)

	content := `// ============================================================================
// Pengendali: ` + titleName + ` (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan nusantara
gunakan json

kelas Pengendali` + titleName + ` {
    bangun() {}

    // GET /` + lowerName + `
    fungsi indeks(req, res) {
        res.kirim_json({
            "status": "sukses",
            "pesan": "Daftar data ` + lowerName + `",
            "data": []
        }, 200)
    }

    // GET /` + lowerName + `/:id
    fungsi lihat(req, res) {
        tetapkan id = req.parameter("id")
        res.kirim_json({
            "status": "sukses",
            "pesan": "Rincian ` + lowerName + `",
            "id": id
        }, 200)
    }

    // POST /` + lowerName + `
    fungsi simpan(req, res) {
        tetapkan data = req.badan_json()
        res.kirim_json({
            "status": "berhasil_dibuat",
            "pesan": "Data ` + lowerName + ` berhasil disimpan",
            "data": data
        }, 201)
    }

    // PUT /` + lowerName + `/:id
    fungsi perbarui(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan data = req.badan_json()
        res.kirim_json({
            "status": "berhasil_diperbarui",
            "id": id,
            "data": data
        }, 200)
    }

    // DELETE /` + lowerName + `/:id
    fungsi hapus(req, res) {
        tetapkan id = req.parameter("id")
        res.kirim_json({
            "status": "berhasil_dihapus",
            "pesan": "` + titleName + ` dengan ID " + id + " berhasil dihapus"
        }, 200)
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeModel(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "model")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	titleName := strings.Title(name)
	lowerName := strings.ToLower(name)

	content := `// ============================================================================
// Model Entitas Data: ` + titleName + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan sql
gunakan peta
gunakan waktu
gunakan daftar

kelas ` + titleName + ` {
    tetapkan id = 0
    tetapkan dibuat_pada = ""

    bangun(data: Peta) {
        jika peta.apakah_ada(data, "id") {
            ini.id = data["id"]
        }
        jika peta.apakah_ada(data, "dibuat_pada") {
            ini.dibuat_pada = data["dibuat_pada"]
        } selain {
            ini.dibuat_pada = waktu.tanggal()
        }
    }

    fungsi ke_peta(): Peta {
        kembalikan {
            "id": ini.id,
            "dibuat_pada": ini.dibuat_pada
        }
    }

    // Operasi Basis Data Fluent (Active Record)
    fungsi semua(db: Bilangan): Daftar {
        kembalikan sql.kueri(db, "SELECT * FROM ` + lowerName + ` ORDER BY id DESC")
    }

    fungsi cari(db: Bilangan, idCari): Peta {
        tetapkan hasil = sql.kueri(db, "SELECT * FROM ` + lowerName + ` WHERE id = " + idCari)
        jika daftar.panjang(hasil) > 0 {
            kembalikan hasil[0]
        }
        kembalikan {}
    }

    fungsi buat(db: Bilangan, data: Peta): Bilangan {
        tetapkan tgl = waktu.tanggal()
        jika peta.apakah_ada(data, "dibuat_pada") {
            tgl = data["dibuat_pada"]
        }
        kembalikan sql.eksekusi(db, "INSERT INTO ` + lowerName + ` (dibuat_pada) VALUES ('" + tgl + "')")
    }

    fungsi hapus_data(db: Bilangan, idHapus): Bilangan {
        kembalikan sql.eksekusi(db, "DELETE FROM ` + lowerName + ` WHERE id = " + idHapus)
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeMiddleware(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "middleware")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	fnName := strings.ToLower(name)
	upperName := strings.ToUpper(name)

	content := `// ============================================================================
// Middleware Nusantara: ` + name + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan nusantara

fungsi ` + fnName + `() {
    kembalikan fungsi(req, res) {
        // Logika pra-pemrosesan permintaan
        tampilkan("[MIDDLEWARE ` + upperName + `] Memproses: " + req.metode + " " + req.jalur)

        // Contoh validasi header jika diperlukan:
        // jika req.header("authorization") == "" {
        //     res.kirim_json({"galat": "Otorisasi ditolak. Token tidak ditemukan."}, 401)
        // }
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

// CreateMigration membuat berkas migrasi baru berstempel waktu di folder migrasi/ (atau sumber/migrasi/)
func CreateMigration(name string) (string, error) {
	targetDir := GetMigrationDir()
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	timestamp := time.Now().Format("20060102150405")
	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	cleanName = strings.ReplaceAll(cleanName, "-", "_")
	fileName := fmt.Sprintf("%s_%s.gku", timestamp, cleanName)
	targetPath := filepath.Join(targetDir, fileName)

	tableName := cleanName
	if strings.HasPrefix(tableName, "buat_tabel_") {
		tableName = strings.TrimPrefix(tableName, "buat_tabel_")
	} else if strings.HasPrefix(tableName, "create_table_") {
		tableName = strings.TrimPrefix(tableName, "create_table_")
	}

	content := `// ============================================================================
// Berkas Migrasi Skema Basis Data Garudaku: ` + cleanName + `
// ============================================================================

gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS ` + tableName + ` (id, dibuat_pada)")
    tampilkan("  [MIGRASI NAIK] Tabel ` + tableName + ` berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS ` + tableName + `")
    tampilkan("  [MIGRASI TURUN] Tabel ` + tableName + ` berhasil dihapus.")
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas migrasi '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeSeeder(name string) (string, error) {
	targetDir := "bibit"
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	cleanName = strings.ReplaceAll(cleanName, "-", "_")
	fileName := cleanName + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas pembenih data '%s' sudah ada", targetPath)
	}

	content := `// ============================================================================
// Berkas Pembenih Data (Seeder): ` + cleanName + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan sql
gunakan waktu

fungsi bibit(db) {
    tampilkan("  [PEMBENIH DATA] Menjalankan pembenihan data: ` + cleanName + `...")
    // Contoh eksekusi:
    // sql.eksekusi(db, "INSERT INTO ` + cleanName + ` (dibuat_pada) VALUES (?)", waktu.tanggal())
    tampilkan("  [PEMBENIH DATA] Pembenihan data ` + cleanName + ` selesai.")
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas bibit '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeKendali(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "kendali")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	titleName := strings.Title(name)
	lowerName := strings.ToLower(name)

	content := `// ============================================================================
// Kendali: ` + titleName + ` (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan nusantara
gunakan json

kelas Kendali` + titleName + ` {
    bangun() {}

    // GET /` + lowerName + `
    fungsi indeks(req, res) {
        res.kirim_json({
            "status": "sukses",
            "pesan": "Daftar data ` + lowerName + `"
        }, 200)
    }

    // GET /` + lowerName + `/:id
    fungsi lihat(req, res) {
        tetapkan id = req.parameter("id")
        res.kirim_json({
            "status": "sukses",
            "pesan": "Detail data ` + lowerName + `",
            "id": id
        }, 200)
    }

    // POST /` + lowerName + `
    fungsi simpan(req, res) {
        tetapkan data = req.badan_json()
        res.kirim_json({
            "status": "berhasil_dibuat",
            "pesan": "Data ` + lowerName + ` berhasil disimpan",
            "data": data
        }, 201)
    }

    // PUT /` + lowerName + `/:id
    fungsi perbarui(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan data = req.badan_json()
        res.kirim_json({
            "status": "berhasil_diperbarui",
            "id": id,
            "data": data
        }, 200)
    }

    // DELETE /` + lowerName + `/:id
    fungsi hapus(req, res) {
        tetapkan id = req.parameter("id")
        res.kirim_json({
            "status": "berhasil_dihapus",
            "id": id
        }, 200)
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas kendali '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeLayanan(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "layanan")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	titleName := strings.Title(name)
	lowerName := strings.ToLower(name)

	content := `// ============================================================================
// Layanan Logika Bisnis: ` + titleName + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan json

kelas Layanan` + titleName + ` {
    bangun() {}

    // Proses bisnis utama
    fungsi proses(data: Peta): Peta {
        tampilkan("[LAYANAN ` + strings.ToUpper(name) + `] Memproses data ` + lowerName + `...")
        kembalikan {
            "status": "sukses",
            "pesan": "Layanan ` + titleName + ` berhasil diproses",
            "data": data
        }
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas layanan '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeGerbang(name string) (string, error) {
	srcDir := getSourceDir()
	targetDir := filepath.Join(srcDir, "gerbang")
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	fileName := strings.ToLower(name) + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas '%s' sudah ada", targetPath)
	}

	fnName := strings.ToLower(name)
	upperName := strings.ToUpper(name)

	content := `// ============================================================================
// Gerbang Penyaring Akses: ` + name + ` (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan nusantara

fungsi gerbang_` + fnName + `() {
    kembalikan fungsi(req, res) {
        tampilkan("[GERBANG ` + upperName + `] Memeriksa akses: " + req.metode + " " + req.jalur)
    }
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas gerbang '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makePasokan(name string) (string, error) {
	targetDir := GetSeederDir()
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori '%s': %w", targetDir, err)
	}

	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))
	cleanName = strings.ReplaceAll(cleanName, "-", "_")
	fileName := cleanName + ".gku"
	targetPath := filepath.Join(targetDir, fileName)

	if _, err := os.Stat(targetPath); err == nil {
		return "", fmt.Errorf("berkas pasokan data '%s' sudah ada", targetPath)
	}

	content := `// ============================================================================
// Berkas Pasokan Data Awal: ` + cleanName + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan sql
gunakan waktu

fungsi pasokan(db) {
    tampilkan("  [PASOKAN DATA] Memasok data: ` + cleanName + `...")
    // Contoh eksekusi:
    // sql.eksekusi(db, "INSERT INTO ` + cleanName + ` (dibuat_pada) VALUES (?)", waktu.tanggal())
    tampilkan("  [PASOKAN DATA] Pasokan data ` + cleanName + ` selesai.")
}
`
	if err := os.WriteFile(targetPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("gagal menulis berkas pasokan '%s': %w", targetPath, err)
	}
	return targetPath, nil
}

func makeCRUD(name string) (string, error) {
	nameClean := strings.TrimSpace(name)
	if nameClean == "" {
		return "", fmt.Errorf("nama entitas CRUD tidak boleh kosong")
	}

	lowerName := strings.ToLower(nameClean)
	titleName := strings.Title(nameClean)
	srcDir := getSourceDir()

	// 1. Direktori-direktori tujuan
	modelDir := filepath.Join(srcDir, "model")
	kendaliDir := filepath.Join(srcDir, "kendali")
	migrasiDir := GetMigrationDir()
	pasokanDir := GetSeederDir()
	tampilanDir := filepath.Join(srcDir, "tampilan", lowerName)

	_ = os.MkdirAll(modelDir, 0755)
	_ = os.MkdirAll(kendaliDir, 0755)
	_ = os.MkdirAll(migrasiDir, 0755)
	_ = os.MkdirAll(pasokanDir, 0755)
	_ = os.MkdirAll(tampilanDir, 0755)

	// 2. Berkas Model (sumber/model/<nama>.gku)
	modelPath := filepath.Join(modelDir, lowerName+".gku")
	modelContent := `// ============================================================================
// Model Entitas Data: ` + titleName + ` (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan sql
gunakan peta
gunakan waktu
gunakan daftar
gunakan teks

kelas ` + titleName + ` {
    tetapkan id = 0
    tetapkan nama = ""
    tetapkan deskripsi = ""
    tetapkan status = "aktif"
    tetapkan dibuat_pada = ""
    tetapkan diperbarui_pada = ""

    bangun(data: Peta) {
        jika peta.apakah_ada(data, "id") {
            ini.id = data["id"]
        }
        jika peta.apakah_ada(data, "nama") {
            ini.nama = data["nama"]
        }
        jika peta.apakah_ada(data, "deskripsi") {
            ini.deskripsi = data["deskripsi"]
        }
        jika peta.apakah_ada(data, "status") {
            ini.status = data["status"]
        }
        jika peta.apakah_ada(data, "dibuat_pada") {
            ini.dibuat_pada = data["dibuat_pada"]
        } selain {
            ini.dibuat_pada = waktu.tanggal()
        }
        jika peta.apakah_ada(data, "diperbarui_pada") {
            ini.diperbarui_pada = data["diperbarui_pada"]
        } selain {
            ini.diperbarui_pada = waktu.tanggal()
        }
    }

    fungsi ke_peta(): Peta {
        kembalikan {
            "id": ini.id,
            "nama": ini.nama,
            "deskripsi": ini.deskripsi,
            "status": ini.status,
            "dibuat_pada": ini.dibuat_pada,
            "diperbarui_pada": ini.diperbarui_pada
        }
    }

    // Mengambil seluruh data ` + lowerName + `
    fungsi semua(db: Bilangan): Daftar {
        kembalikan sql.kueri(db, "SELECT * FROM ` + lowerName + ` ORDER BY id DESC")
    }

    // Mencari data ` + lowerName + ` berdasarkan ID
    fungsi cari(db: Bilangan, idCari): Peta {
        tetapkan hasil = sql.kueri(db, "SELECT * FROM ` + lowerName + ` WHERE id = " + idCari)
        jika daftar.panjang(hasil) > 0 {
            kembalikan hasil[0]
        }
        kembalikan {}
    }

    // Membuat data ` + lowerName + ` baru
    fungsi buat(db: Bilangan, data: Peta): Bilangan {
        tetapkan tgl = waktu.tanggal()
        tetapkan n = ""
        tetapkan d = ""
        tetapkan st = "aktif"
        jika peta.apakah_ada(data, "nama") {
            n = data["nama"]
        }
        jika peta.apakah_ada(data, "deskripsi") {
            d = data["deskripsi"]
        }
        jika peta.apakah_ada(data, "status") {
            st = data["status"]
        }
        tetapkan sqlKueri = "INSERT INTO ` + lowerName + ` (nama, deskripsi, status, dibuat_pada, diperbarui_pada) VALUES ('" + n + "', '" + d + "', '" + st + "', '" + tgl + "', '" + tgl + "')"
        kembalikan sql.eksekusi(db, sqlKueri)
    }

    // Memperbarui data ` + lowerName + `
    fungsi perbarui(db: Bilangan, idUbah, data: Peta): Bilangan {
        tetapkan tgl = waktu.tanggal()
        tetapkan n = ""
        tetapkan d = ""
        tetapkan st = "aktif"
        jika peta.apakah_ada(data, "nama") {
            n = data["nama"]
        }
        jika peta.apakah_ada(data, "deskripsi") {
            d = data["deskripsi"]
        }
        jika peta.apakah_ada(data, "status") {
            st = data["status"]
        }
        tetapkan sqlKueri = "UPDATE ` + lowerName + ` SET nama = '" + n + "', deskripsi = '" + d + "', status = '" + st + "', diperbarui_pada = '" + tgl + "' WHERE id = " + idUbah
        kembalikan sql.eksekusi(db, sqlKueri)
    }

    // Menghapus data ` + lowerName + `
    fungsi hapus(db: Bilangan, idHapus): Bilangan {
        kembalikan sql.eksekusi(db, "DELETE FROM ` + lowerName + ` WHERE id = " + idHapus)
    }
}
`
	if err := os.WriteFile(modelPath, []byte(modelContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat model: %w", err)
	}

	// 3. Berkas Migrasi (sumber/migrasi/<timestamp>_buat_tabel_<nama>.gku)
	timestamp := time.Now().Format("20060102150405")
	migrasiPath := filepath.Join(migrasiDir, fmt.Sprintf("%s_buat_tabel_%s.gku", timestamp, lowerName))
	migrasiContent := `// ============================================================================
// Berkas Migrasi Skema Basis Data Garudaku: buat_tabel_` + lowerName + `
// ============================================================================

gunakan sql

fungsi naik(db) {
    tetapkan kueri = "CREATE TABLE IF NOT EXISTS ` + lowerName + ` (id INTEGER PRIMARY KEY AUTOINCREMENT, nama TEXT NOT NULL, deskripsi TEXT, status TEXT DEFAULT 'aktif', dibuat_pada TEXT, diperbarui_pada TEXT)"
    sql.eksekusi(db, kueri)
    tampilkan("  [MIGRASI NAIK] Tabel ` + lowerName + ` berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS ` + lowerName + `")
    tampilkan("  [MIGRASI TURUN] Tabel ` + lowerName + ` berhasil dihapus.")
}
`
	if err := os.WriteFile(migrasiPath, []byte(migrasiContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat migrasi: %w", err)
	}

	// 4. Berkas Pasokan (sumber/pasokan/<nama>_pasokan.gku)
	pasokanPath := filepath.Join(pasokanDir, lowerName+"_pasokan.gku")
	pasokanContent := `// ============================================================================
// Berkas Pasokan Data Awal (Seeder): ` + lowerName + `
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan sql
gunakan waktu

fungsi pasokan(db) {
    tampilkan("  [PASOKAN DATA] Memasok data awal untuk: ` + lowerName + `...")
    tetapkan tgl = waktu.tanggal()
    sql.eksekusi(db, "INSERT INTO ` + lowerName + ` (nama, deskripsi, status, dibuat_pada, diperbarui_pada) VALUES ('` + titleName + ` Perdana', 'Data awal ` + lowerName + ` nomor 1', 'aktif', '" + tgl + "', '" + tgl + "')")
    sql.eksekusi(db, "INSERT INTO ` + lowerName + ` (nama, deskripsi, status, dibuat_pada, diperbarui_pada) VALUES ('` + titleName + ` Unggulan', 'Data awal ` + lowerName + ` nomor 2 dengan prioritas', 'aktif', '" + tgl + "', '" + tgl + "')")
    sql.eksekusi(db, "INSERT INTO ` + lowerName + ` (nama, deskripsi, status, dibuat_pada, diperbarui_pada) VALUES ('` + titleName + ` Arsip', 'Data awal ` + lowerName + ` nomor 3 untuk arsip', 'nonaktif', '" + tgl + "', '" + tgl + "')")
    tampilkan("  [PASOKAN DATA] Pasokan data ` + lowerName + ` selesai.")
}
`
	if err := os.WriteFile(pasokanPath, []byte(pasokanContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat pasokan data: %w", err)
	}

	// 5. Berkas Kendali (sumber/kendali/<nama>_kendali.gku)
	kendaliPath := filepath.Join(kendaliDir, lowerName+"_kendali.gku")
	kendaliContent := `// ============================================================================
// Kendali CRUD: ` + titleName + ` (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan nusantara
gunakan json
gunakan sql
gunakan sistem
gunakan teks
gunakan daftar
gunakan peta
gunakan ` + lowerName + `

kelas Kendali` + titleName + ` {
    bangun() {}

    fungsi buka_db(): Bilangan {
        tetapkan dbFile = "aplikasi.db"
        tetapkan envDb = sistem.lingkungan("BASIS_DATA")
        jika teks.panjang(envDb) > 0 {
            dbFile = envDb
        }
        kembalikan sql.buka(dbFile)
    }

    // GET /` + lowerName + `
    fungsi indeks(req, res) {
        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        tetapkan dataList = model.semua(db)
        sql.tutup(db)

        tetapkan tipeTerima = req.header("accept")
        jika teks.indeks(tipeTerima, "application/json") >= 0 {
            res.kirim_json({
                "status": "sukses",
                "total": daftar.panjang(dataList),
                "data": dataList
            }, 200)
            kembalikan
        }

        res.sajikan("` + lowerName + `/indeks", {
            "judul": "Daftar ` + titleName + `",
            "entitas": "` + lowerName + `",
            "daftar": dataList,
            "total": daftar.panjang(dataList)
        })
    }

    // GET /` + lowerName + `/tambah
    fungsi tambah(req, res) {
        res.sajikan("` + lowerName + `/formulir", {
            "judul": "Tambah ` + titleName + ` Baru",
            "entitas": "` + lowerName + `",
            "aksi": "/` + lowerName + `",
            "item": { "nama": "", "deskripsi": "", "status": "aktif" }
        })
    }

    // POST /` + lowerName + `
    fungsi simpan(req, res) {
        tetapkan payload = req.badan_json()
        jika !peta.apakah_ada(payload, "nama") || teks.panjang(payload["nama"]) == 0 {
            payload = req.kueri
        }

        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        model.buat(db, payload)
        sql.tutup(db)

        tetapkan tipeTerima = req.header("accept")
        jika teks.indeks(tipeTerima, "application/json") >= 0 {
            res.kirim_json({
                "status": "berhasil_dibuat",
                "pesan": "Data ` + lowerName + ` berhasil disimpan"
            }, 201)
            kembalikan
        }

        res.alihkan("/` + lowerName + `", 302)
    }

    // GET /` + lowerName + `/:id
    fungsi lihat(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        tetapkan item = model.cari(db, id)
        sql.tutup(db)

        jika !peta.apakah_ada(item, "id") {
            res.kirim_json({"galat": "Data ` + lowerName + ` tidak ditemukan"}, 404)
            kembalikan
        }

        res.kirim_json({
            "status": "sukses",
            "data": item
        }, 200)
    }

    // GET /` + lowerName + `/:id/ubah
    fungsi ubah(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        tetapkan item = model.cari(db, id)
        sql.tutup(db)

        jika !peta.apakah_ada(item, "id") {
            res.kirim_teks("Data ` + lowerName + ` tidak ditemukan", 404)
            kembalikan
        }

        res.sajikan("` + lowerName + `/formulir", {
            "judul": "Ubah ` + titleName + ` #" + id,
            "entitas": "` + lowerName + `",
            "aksi": "/` + lowerName + `/" + id + "/ubah",
            "item": item
        })
    }

    // POST & PUT /` + lowerName + `/:id/ubah
    fungsi perbarui(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan payload = req.badan_json()
        jika !peta.apakah_ada(payload, "nama") || teks.panjang(payload["nama"]) == 0 {
            payload = req.kueri
        }

        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        model.perbarui(db, id, payload)
        sql.tutup(db)

        tetapkan tipeTerima = req.header("accept")
        jika teks.indeks(tipeTerima, "application/json") >= 0 {
            res.kirim_json({
                "status": "berhasil_diperbarui",
                "pesan": "Data ` + lowerName + ` berhasil diperbarui"
            }, 200)
            kembalikan
        }

        res.alihkan("/` + lowerName + `", 302)
    }

    // POST & DELETE /` + lowerName + `/:id/hapus
    fungsi hapus(req, res) {
        tetapkan id = req.parameter("id")
        tetapkan db = ini.buka_db()
        tetapkan model = ` + titleName + `({})
        model.hapus(db, id)
        sql.tutup(db)

        tetapkan tipeTerima = req.header("accept")
        jika teks.indeks(tipeTerima, "application/json") >= 0 {
            res.kirim_json({
                "status": "berhasil_dihapus",
                "pesan": "Data ` + lowerName + ` berhasil dihapus"
            }, 200)
            kembalikan
        }

        res.alihkan("/` + lowerName + `", 302)
    }
}
`
	if err := os.WriteFile(kendaliPath, []byte(kendaliContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat kendali: %w", err)
	}

	// 6. Berkas Tampilan HTML (indeks.html & formulir.html)
	indeksPath := filepath.Join(tampilanDir, "indeks.html")
	indeksContent := `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ judul }} — Framework Nusantara</title>
    <link rel="stylesheet" href="/publik/css/gaya.css">
    <style>
        .crud-container { max-width: 1040px; margin: 3rem auto; padding: 0 1.5rem; }
        .header-bar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem; border-bottom: 1px solid #1f2937; padding-bottom: 1.25rem; }
        .header-title h1 { margin: 0; font-size: 1.75rem; font-weight: 700; color: #f9fafb; letter-spacing: -0.02em; }
        .header-title p { margin: 0.25rem 0 0 0; font-size: 0.875rem; color: #94a3b8; }
        .table-card { background: #111827; border: 1px solid #1f2937; border-radius: 8px; overflow: hidden; box-shadow: 0 4px 20px rgba(0,0,0,0.3); }
        .data-table { width: 100%; border-collapse: collapse; text-align: left; }
        .data-table th { background: #1e293b; color: #cbd5e1; font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.05em; padding: 0.875rem 1.25rem; border-bottom: 1px solid #334155; }
        .data-table td { padding: 1rem 1.25rem; border-bottom: 1px solid #1f2937; color: #e2e8f0; font-size: 0.875rem; vertical-align: middle; }
        .data-table tr:hover { background: #172033; }
        .badge { display: inline-block; padding: 0.25rem 0.6rem; border-radius: 9999px; font-size: 0.75rem; font-weight: 600; text-transform: capitalize; }
        .badge-aktif { background: rgba(16, 185, 129, 0.15); color: #34d399; border: 1px solid rgba(16, 185, 129, 0.3); }
        .badge-nonaktif { background: rgba(148, 163, 184, 0.15); color: #94a3b8; border: 1px solid rgba(148, 163, 184, 0.3); }
        .btn { display: inline-flex; align-items: center; justify-content: center; padding: 0.5rem 1rem; font-size: 0.875rem; font-weight: 600; border-radius: 6px; text-decoration: none; border: none; cursor: pointer; transition: all 0.15s ease; }
        .btn-primary { background: #fbbf24; color: #0f172a; }
        .btn-primary:hover { background: #f59e0b; }
        .btn-outline { background: transparent; color: #cbd5e1; border: 1px solid #334155; }
        .btn-outline:hover { background: #1e293b; color: #ffffff; border-color: #64748b; }
        .btn-danger { background: rgba(239, 68, 68, 0.12); color: #f87171; border: 1px solid rgba(239, 68, 68, 0.3); }
        .btn-danger:hover { background: #ef4444; color: #ffffff; }
        .btn-sm { padding: 0.25rem 0.65rem; font-size: 0.75rem; margin-left: 0.35rem; }
        .empty-box { padding: 3.5rem 2rem; text-align: center; color: #94a3b8; font-size: 0.95rem; }
    </style>
</head>
<body style="background: #0b0f19; color: #f9fafb; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;">
    <div class="crud-container">
        <div class="header-bar">
            <div class="header-title">
                <h1>{{ judul }}</h1>
                <p>Framework Nusantara &bull; Total data: <strong>{{ total }}</strong></p>
            </div>
            <div>
                <a href="/{{ entitas }}/tambah" class="btn btn-primary">+ Tambah {{ entitas }}</a>
            </div>
        </div>

        <div class="table-card">
            <table class="data-table">
                <thead>
                    <tr>
                        <th style="width: 70px;">ID</th>
                        <th>Nama</th>
                        <th>Deskripsi</th>
                        <th style="width: 110px;">Status</th>
                        <th style="width: 170px;">Dibuat Pada</th>
                        <th style="width: 140px; text-align: right;">Aksi</th>
                    </tr>
                </thead>
                <tbody>
                    {% untuk baris di daftar %}
                    <tr>
                        <td style="font-family: monospace; color: #94a3b8;">#{{ baris.id }}</td>
                        <td style="font-weight: 600; color: #ffffff;">{{ baris.nama }}</td>
                        <td style="color: #94a3b8;">{{ baris.deskripsi }}</td>
                        <td>
                            <span class="badge badge-aktif">{{ baris.status }}</span>
                        </td>
                        <td style="font-family: monospace; font-size: 0.75rem; color: #94a3b8;">{{ baris.dibuat_pada }}</td>
                        <td style="text-align: right;">
                            <a href="/{{ entitas }}/{{ baris.id }}/ubah" class="btn btn-outline btn-sm">Ubah</a>
                            <form method="POST" action="/{{ entitas }}/{{ baris.id }}/hapus" style="display: inline;" onsubmit="return confirm('Hapus data ini?');">
                                <button type="submit" class="btn btn-danger btn-sm">Hapus</button>
                            </form>
                        </td>
                    </tr>
                    {% akhir_untuk %}
                    {% jika total == 0 %}
                    <tr>
                        <td colspan="6" class="empty-box">
                            Belum ada data {{ entitas }}. Silakan klik tombol <strong>+ Tambah {{ entitas }}</strong> untuk mulai mengisi data.
                        </td>
                    </tr>
                    {% akhir_jika %}
                </tbody>
            </table>
        </div>
    </div>
</body>
</html>
`
	if err := os.WriteFile(indeksPath, []byte(indeksContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat tampilan indeks: %w", err)
	}

	formulirPath := filepath.Join(tampilanDir, "formulir.html")
	formulirContent := `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ judul }} — Framework Nusantara</title>
    <link rel="stylesheet" href="/publik/css/gaya.css">
    <style>
        .form-container { max-width: 640px; margin: 3.5rem auto; padding: 0 1.5rem; }
        .back-link { display: inline-flex; align-items: center; color: #94a3b8; font-size: 0.875rem; text-decoration: none; margin-bottom: 1.5rem; transition: color 0.15s; }
        .back-link:hover { color: #fbbf24; }
        .card { background: #111827; border: 1px solid #1f2937; border-radius: 8px; padding: 2rem; box-shadow: 0 4px 20px rgba(0,0,0,0.3); }
        .card h2 { margin: 0 0 1.5rem 0; font-size: 1.35rem; color: #f9fafb; border-bottom: 1px solid #1f2937; padding-bottom: 0.75rem; }
        .form-group { margin-bottom: 1.25rem; }
        .form-label { display: block; font-size: 0.875rem; font-weight: 600; color: #cbd5e1; margin-bottom: 0.5rem; }
        .form-input, .form-textarea, .form-select { width: 100%; box-sizing: border-box; background: #0f172a; border: 1px solid #334155; border-radius: 6px; padding: 0.7rem 0.85rem; color: #f8fafc; font-size: 0.875rem; outline: none; transition: border-color 0.15s; }
        .form-input:focus, .form-textarea:focus, .form-select:focus { border-color: #fbbf24; box-shadow: 0 0 0 2px rgba(251, 191, 36, 0.15); }
        .btn { display: inline-flex; align-items: center; justify-content: center; padding: 0.65rem 1.25rem; font-size: 0.875rem; font-weight: 600; border-radius: 6px; text-decoration: none; border: none; cursor: pointer; transition: all 0.15s ease; }
        .btn-primary { background: #fbbf24; color: #0f172a; }
        .btn-primary:hover { background: #f59e0b; }
        .btn-secondary { background: transparent; color: #94a3b8; margin-left: 0.75rem; }
        .btn-secondary:hover { color: #ffffff; }
    </style>
</head>
<body style="background: #0b0f19; color: #f9fafb; font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;">
    <div class="form-container">
        <a href="/{{ entitas }}" class="back-link">&larr; Kembali ke Daftar {{ entitas }}</a>
        <div class="card">
            <h2>{{ judul }}</h2>
            <form method="POST" action="{{ aksi }}">
                <div class="form-group">
                    <label class="form-label" for="nama">Nama {{ entitas }} *</label>
                    <input type="text" id="nama" name="nama" class="form-input" value="{{ item.nama }}" required autofocus placeholder="Masukkan nama...">
                </div>
                <div class="form-group">
                    <label class="form-label" for="deskripsi">Deskripsi</label>
                    <textarea id="deskripsi" name="deskripsi" rows="4" class="form-textarea" placeholder="Tuliskan keterangan detail...">{{ item.deskripsi }}</textarea>
                </div>
                <div class="form-group">
                    <label class="form-label" for="status">Status</label>
                    <select id="status" name="status" class="form-select">
                        <option value="aktif">Aktif</option>
                        <option value="nonaktif">Nonaktif</option>
                    </select>
                </div>
                <div style="margin-top: 2rem; display: flex; align-items: center;">
                    <button type="submit" class="btn btn-primary">Simpan Data</button>
                    <a href="/{{ entitas }}" class="btn btn-secondary">Batal</a>
                </div>
            </form>
        </div>
    </div>
</body>
</html>
`
	if err := os.WriteFile(formulirPath, []byte(formulirContent), 0644); err != nil {
		return "", fmt.Errorf("gagal membuat tampilan formulir: %w", err)
	}

	summary := fmt.Sprintf(`================================================================================
PERANCAH CRUD '%s' BERHASIL DIBUAT DENGAN LENGKAP!
================================================================================
Berkas Komponen yang Dihasilkan:
  1. [Model]      %s
  2. [Kendali]    %s
  3. [Migrasi]    %s
  4. [Pasokan]    %s
  5. [Tampilan]   %s
  6. [Tampilan]   %s

Langkah Selanjutnya:
  1. Jalankan migrasi dan isi data awal:
     garudaku migrasi jalankan --pasokan

  2. Daftarkan rute di sumber/rute/web.gku atau sumber/utama.gku:
     gunakan %s_kendali
     tetapkan kendali%s = Kendali%s()
     app.sumber("/%s", kendali%s)

  3. Jalankan peladen dan buka di peramban:
     garudaku jalankan
     http://localhost:8080/%s
================================================================================
`,
		nameClean,
		modelPath,
		kendaliPath,
		migrasiPath,
		pasokanPath,
		indeksPath,
		formulirPath,
		lowerName,
		titleName,
		titleName,
		lowerName,
		titleName,
		lowerName,
	)

	return summary, nil
}

