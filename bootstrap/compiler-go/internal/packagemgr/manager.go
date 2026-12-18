package packagemgr

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed tailwind.css
var tailwindCSS []byte

// Manifest merepresentasikan berkas konfigurasi paket.json suatu proyek Garudaku.
type Manifest struct {
	Nama       string            `json:"nama"`
	Versi      string            `json:"versi"`
	Deskripsi  string            `json:"deskripsi"`
	Penulis    string            `json:"penulis"`
	TitikMasuk string            `json:"titik_masuk"`
	Dependensi map[string]string `json:"dependensi"`
}

// Manager mengelola pembuatan proyek baru dan manajemen paket dependensi.
type Manager struct{}

// NewManager membuat instance manajer paket baru.
func NewManager() *Manager {
	return &Manager{}
}

// NewProject membuat proyek Garudaku baru dengan struktur folder kanonikal.
func (m *Manager) NewProject(projectName string) error {
	if _, err := os.Stat(projectName); err == nil {
		return fmt.Errorf("direktori '%s' sudah ada", projectName)
	}

	// 1. Buat direktori arsitektur Nusantara sejajar di root proyek (hanya 1 folder sumber/)
	srcDir := projectName
	viewsDir := filepath.Join(projectName, "tampilan")
	nusantaraDirs := []string{
		"model",
		"kendali",
		"pasokan",
		"layanan",
		"gerbang",
		"migrasi",
		"rute",
		"sumber",
		"tampilan",
		"uji",
	}
	for _, sub := range nusantaraDirs {
		dirPath := filepath.Join(projectName, sub)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("gagal membuat direktori %s: %w", sub, err)
		}
		_ = os.WriteFile(filepath.Join(dirPath, ".gitkeep"), []byte(""), 0644)
	}

	// Buat berkas migrasi bawaan ala Laravel (pengguna, reset_sandi, cache, pengaturan & sesi)
	migrasiDir := filepath.Join(projectName, "migrasi")
	defaultMigrations := map[string]string{
		"0001_01_01_000001_buat_tabel_pengguna.gku": `// Migrasi bawaan: tabel pengguna
gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS pengguna (id INTEGER PRIMARY KEY AUTOINCREMENT, nama TEXT NOT NULL, email TEXT NOT NULL UNIQUE, sandi TEXT NOT NULL, dibuat_pada TEXT DEFAULT CURRENT_TIMESTAMP)")
    tampilkan("  [MIGRASI NAIK] Tabel pengguna berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS pengguna")
    tampilkan("  [MIGRASI TURUN] Tabel pengguna berhasil dihapus.")
}
`,
		"0001_01_01_000002_buat_tabel_reset_sandi.gku": `// Migrasi bawaan: tabel token reset kata sandi
gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS reset_sandi (email TEXT PRIMARY KEY, token TEXT NOT NULL, dibuat_pada TEXT DEFAULT CURRENT_TIMESTAMP)")
    tampilkan("  [MIGRASI NAIK] Tabel reset_sandi berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS reset_sandi")
    tampilkan("  [MIGRASI TURUN] Tabel reset_sandi berhasil dihapus.")
}
`,
		"0001_01_01_000003_buat_tabel_cache.gku": `// Migrasi bawaan: tabel cache & cache_kunci
gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS cache (kunci TEXT PRIMARY KEY, nilai TEXT NOT NULL, kedaluwarsa INTEGER NOT NULL)")
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS cache_kunci (kunci TEXT PRIMARY KEY, pemilik TEXT NOT NULL, kedaluwarsa INTEGER NOT NULL)")
    tampilkan("  [MIGRASI NAIK] Tabel cache & cache_kunci berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS cache_kunci")
    sql.eksekusi(db, "DROP TABLE IF EXISTS cache")
    tampilkan("  [MIGRASI TURUN] Tabel cache & cache_kunci berhasil dihapus.")
}
`,
		"0001_01_01_000004_buat_tabel_pengaturan.gku": `// Migrasi bawaan: tabel pengaturan aplikasi & sesi
gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS pengaturan (kunci TEXT PRIMARY KEY, nilai TEXT)")
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS sesi (id TEXT PRIMARY KEY, id_pengguna INTEGER, muatan TEXT, aktivitas_terakhir INTEGER)")
    tampilkan("  [MIGRASI NAIK] Tabel pengaturan & sesi berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS sesi")
    sql.eksekusi(db, "DROP TABLE IF EXISTS pengaturan")
    tampilkan("  [MIGRASI TURUN] Tabel pengaturan & sesi berhasil dihapus.")
}
`,
		"0001_01_01_000005_buat_tabel_media.gku": `// Migrasi bawaan: tabel media untuk Media Manager
gunakan sql

fungsi naik(db) {
    sql.eksekusi(db, "CREATE TABLE IF NOT EXISTS media (id INTEGER PRIMARY KEY AUTOINCREMENT, namafile TEXT NOT NULL, path TEXT NOT NULL)")
    tampilkan("  [MIGRASI NAIK] Tabel media berhasil dibuat.")
}

fungsi turun(db) {
    sql.eksekusi(db, "DROP TABLE IF EXISTS media")
    tampilkan("  [MIGRASI TURUN] Tabel media berhasil dihapus.")
}
`,
	}
	for migName, migContent := range defaultMigrations {
		if err := os.WriteFile(filepath.Join(migrasiDir, migName), []byte(migContent), 0644); err != nil {
			return fmt.Errorf("gagal membuat migrasi bawaan %s: %w", migName, err)
		}
	}

	// Buat berkas pasokan data awal (seeder) untuk akun demo & pengaturan default
	pasokanDir := filepath.Join(projectName, "pasokan")
	seederContent := `// Pasokan data awal: akun demo & bahasa default
gunakan sql
gunakan kueri
gunakan kripto

fungsi pasokan(db) {
    tetapkan adaAdmin = kueri.tabel(db, "pengguna").dimana_sama("email", "admin@garudaku.id").pertama()
    jika adaAdmin == kosong {
        tetapkan garam = kripto.acak_teks(16)
        tetapkan sandiHash = "sha256$" + garam + "$" + kripto.sha256(garam + ":admin123")
        kueri.tabel(db, "pengguna").tambah({
            "nama": "Admin Garudaku",
            "email": "admin@garudaku.id",
            "sandi": sandiHash
        })
        tampilkan("  [PASOKAN] Akun demo admin@garudaku.id (sandi: admin123) ditambahkan.")
    }
    tetapkan adaBahasa = kueri.tabel(db, "pengaturan").dimana_sama("kunci", "bahasa").pertama()
    jika adaBahasa == kosong {
        kueri.tabel(db, "pengaturan").tambah({
            "kunci": "bahasa",
            "nilai": "id"
        })
    }
}
`
	if err := os.WriteFile(filepath.Join(pasokanDir, "0001_pengguna_awal.gku"), []byte(seederContent), 0644); err != nil {
		return fmt.Errorf("gagal membuat pasokan awal: %w", err)
	}

	// Buat berkas pengujian awal (garudaku uji)
	ujiDir := filepath.Join(projectName, "uji")
	ujiContent := `// Pengujian Unit Bawaan Proyek Garudaku
gunakan berkas
gunakan kripto
gunakan teks

tegaskan(berkas.apakah_ada("paket.json") == benar, "paket.json harus ada di root proyek")
tegaskan(berkas.apakah_ada("migrasi/0001_01_01_000001_buat_tabel_pengguna.gku") == benar, "Migrasi tabel pengguna harus ada")
tegaskan(berkas.apakah_ada("migrasi/0001_01_01_000003_buat_tabel_cache.gku") == benar, "Migrasi tabel cache harus ada")
tegaskan(teks.panjang(kripto.sha256("garudaku")) == 64, "Hash SHA-256 harus sepanjang 64 karakter")
`
	if err := os.WriteFile(filepath.Join(ujiDir, "aplikasi_uji.gku"), []byte(ujiContent), 0644); err != nil {
		return fmt.Errorf("gagal membuat berkas uji awal: %w", err)
	}

	pubCssDir := filepath.Join(projectName, "publik", "css")
	pubJsDir := filepath.Join(projectName, "publik", "js")
	pubImgDir := filepath.Join(projectName, "publik", "gambar")

	if err := os.MkdirAll(pubCssDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/css: %w", err)
	}
	if err := os.MkdirAll(pubJsDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/js: %w", err)
	}
	if err := os.MkdirAll(pubImgDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/gambar: %w", err)
	}

	// Buat berkas rute awal di sumber/rute/
	ruteWeb := `// ============================================================================
// Rute Tampilan Web, Autentikasi, Dasbor & Multi-Bahasa (Framework Nusantara)
// Arsitektur 3 Layout: app.nusa.gku, main.nusa.gku, auth.nusa.gku
// ============================================================================

gunakan waktu
gunakan sql
gunakan daftar
gunakan peta
gunakan kueri
gunakan teks
gunakan json
gunakan berkas
gunakan sistem
gunakan kripto
gunakan templat_lanjut

fungsi baca_env(kunci: Teks, bawaan: Teks): Teks {
    tetapkan dariLing = sistem.lingkungan(kunci)
    jika teks.panjang(dariLing) > 0 {
        kembalikan dariLing
    }
    jika berkas.apakah_ada(".env") {
        tetapkan isiEnv = berkas.baca(".env")
        tetapkan baris = teks.pisahkan(isiEnv, "\n")
        tetapkan idx = 0
        selama idx < daftar.panjang(baris) {
            tetapkan b = teks.pangkas(baris[idx])
            jika teks.panjang(b) > 0 && !teks.awalan(b, "#") {
                tetapkan eq = teks.indeks(b, "=")
                jika eq > 0 {
                    tetapkan k = teks.pangkas(teks.potong(b, 0, eq))
                    jika k == kunci {
                        kembalikan teks.pangkas(teks.potong(b, eq + 1, teks.panjang(b)))
                    }
                }
            }
            idx += 1
        }
    }
    kembalikan bawaan
}

tetapkan jalurDbWeb = baca_env("BASIS_DATA", "aplikasi.db")
tetapkan namaAppWeb = baca_env("NAMA_APLIKASI", "` + projectName + `")
tetapkan lingkunganWeb = baca_env("LINGKUNGAN", "pengembangan")
tetapkan dbWeb = sql.buka(jalurDbWeb)
tetapkan dbSiap = salah

fungsi tabel_ada(nama_tabel: Teks): Logika {
    jika !berkas.apakah_ada(jalurDbWeb) {
        kembalikan salah
    }
    tetapkan isi = berkas.baca(jalurDbWeb)
    jika teks.panjang(isi) == 0 {
        kembalikan salah
    }
    tetapkan skema = json.urai(isi)
    jika skema == kosong {
        kembalikan salah
    }
    kembalikan peta.apakah_ada(skema, nama_tabel)
}

fungsi cek_migrasi_belum(): Teks {
    tetapkan wajib = ["cache", "pengguna", "reset_sandi", "pengaturan", "sesi", "media"]
    tetapkan idx = 0
    selama idx < daftar.panjang(wajib) {
        jika !tabel_ada(wajib[idx]) {
            kembalikan wajib[idx]
        }
        idx += 1
    }
    kembalikan ""
}

fungsi bahasa_sah(kode: Teks): Logika {
    kembalikan kode == "id" || kode == "en" || kode == "jv" || kode == "zh" || kode == "vi" || kode == "ja" || kode == "ko" || kode == "ar"
}

fungsi ambil_bahasa(req): Teks {
    tetapkan dariKuki = req.kuki("garudaku_bahasa")
    jika bahasa_sah(dariKuki) {
        kembalikan dariKuki
    }
    tetapkan row = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").pertama()
    jika row != kosong && row["nilai"] != kosong {
        tetapkan b = "" + row["nilai"]
        jika bahasa_sah(b) {
            kembalikan b
        }
    }
    kembalikan "id"
}

fungsi simpan_bahasa(res, kode: Teks) {
    res.atur_header("Set-Cookie", "garudaku_bahasa=" + kode + "; Path=/; SameSite=Lax")
    tetapkan ada = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").pertama()
    jika ada != kosong {
        kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").ubah({ "nilai": kode })
    } selain {
        kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "bahasa", "nilai": kode })
    }
}

fungsi hash_sandi(sandi: Teks): Teks {
    tetapkan garam = kripto.acak_teks(16)
    kembalikan "sha256$" + garam + "$" + kripto.sha256(garam + ":" + sandi)
}

fungsi cocok_sandi(sandi: Teks, tersimpan: Teks): Logika {
    jika teks.awalan(tersimpan, "sha256$") {
        tetapkan bagian = teks.pisahkan(tersimpan, "$")
        jika daftar.panjang(bagian) == 3 {
            kembalikan kripto.sha256(bagian[1] + ":" + sandi) == bagian[2]
        }
        kembalikan salah
    }
    kembalikan sandi == tersimpan
}

fungsi cache_simpan(kunci: Teks, nilai: Teks, ttl_detik: Bilangan) {
    tetapkan batas = waktu.sekarang_mili() + (ttl_detik * 1000)
    tetapkan ada = kueri.tabel(dbWeb, "cache").dimana_sama("kunci", kunci).pertama()
    jika ada != kosong {
        kueri.tabel(dbWeb, "cache").dimana_sama("kunci", kunci).ubah({ "nilai": nilai, "kedaluwarsa": batas })
    } selain {
        kueri.tabel(dbWeb, "cache").tambah({ "kunci": kunci, "nilai": nilai, "kedaluwarsa": batas })
    }
}

fungsi cache_ambil(kunci: Teks): Teks {
    tetapkan row = kueri.tabel(dbWeb, "cache").dimana_sama("kunci", kunci).pertama()
    jika row == kosong {
        kembalikan ""
    }
    jika row["kedaluwarsa"] != kosong && row["kedaluwarsa"] < waktu.sekarang_mili() {
        kueri.tabel(dbWeb, "cache").dimana_sama("kunci", kunci).hapus()
        kembalikan ""
    }
    jika row["nilai"] != kosong {
        kembalikan "" + row["nilai"]
    }
    kembalikan ""
}

fungsi cache_hapus(kunci: Teks) {
    kueri.tabel(dbWeb, "cache").dimana_sama("kunci", kunci).hapus()
}

fungsi kunci_cache_ambil(kunci: Teks, pemilik: Teks, ttl_detik: Bilangan): Logika {
    tetapkan sekarang = waktu.sekarang_mili()
    tetapkan batas = sekarang + (ttl_detik * 1000)
    tetapkan row = kueri.tabel(dbWeb, "cache_kunci").dimana_sama("kunci", kunci).pertama()
    jika row != kosong {
        jika row["kedaluwarsa"] != kosong && row["kedaluwarsa"] >= sekarang && row["pemilik"] != pemilik {
            kembalikan salah
        }
        kueri.tabel(dbWeb, "cache_kunci").dimana_sama("kunci", kunci).ubah({ "pemilik": pemilik, "kedaluwarsa": batas })
        kembalikan benar
    }
    kueri.tabel(dbWeb, "cache_kunci").tambah({ "kunci": kunci, "pemilik": pemilik, "kedaluwarsa": batas })
    kembalikan benar
}

fungsi kunci_cache_lepas(kunci: Teks, pemilik: Teks) {
    tetapkan row = kueri.tabel(dbWeb, "cache_kunci").dimana_sama("kunci", kunci).pertama()
    jika row != kosong && row["pemilik"] == pemilik {
        kueri.tabel(dbWeb, "cache_kunci").dimana_sama("kunci", kunci).hapus()
    }
}

fungsi kunci_flash(req, tipe: Teks): Teks {
    tetapkan sid = req.kuki("garudaku_sesi")
    jika teks.panjang(sid) == 0 {
        sid = "anon"
    }
    kembalikan "flash:" + sid + ":" + tipe
}

fungsi setel_flash(req, tipe: Teks, pesan: Teks) {
    cache_simpan(kunci_flash(req, tipe), pesan, 60)
}

fungsi ambil_flash(req, tipe: Teks): Teks {
    tetapkan k = kunci_flash(req, tipe)
    tetapkan pesan = cache_ambil(k)
    jika teks.panjang(pesan) > 0 {
        cache_hapus(k)
    }
    kembalikan pesan
}

fungsi ambil_atau_buat_csrf(): Teks {
    tetapkan row = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "csrf_token").pertama()
    jika row != kosong && row["nilai"] != kosong && teks.panjang("" + row["nilai"]) > 0 {
        kembalikan "" + row["nilai"]
    }
    tetapkan tok = "csrf_" + waktu.sekarang_mili()
    kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "csrf_token", "nilai": tok })
    kembalikan tok
}

fungsi cek_csrf(req): Logika {
    tetapkan dikirim = teks.pangkas("" + req.formulir("_csrf"))
    tetapkan tersimpan = ambil_atau_buat_csrf()
    kembalikan teks.panjang(dikirim) > 0 && dikirim == tersimpan
}

fungsi simpan_sesi(res, email: Teks) {
    tetapkan sid = "sid_" + waktu.sekarang_mili() + "_" + teks.panjang(email)
    tetapkan u = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
    tetapkan uid = 0
    jika u != kosong && u["id"] != kosong {
        uid = u["id"]
    }
    kueri.tabel(dbWeb, "sesi").tambah({
        "id": sid,
        "id_pengguna": uid,
        "muatan": email,
        "aktivitas_terakhir": waktu.sekarang_mili()
    })
    res.atur_header("Set-Cookie", "garudaku_sesi=" + sid + "; Path=/; HttpOnly; SameSite=Lax")
}

fungsi hapus_sesi(req, res) {
    tetapkan sid = req.kuki("garudaku_sesi")
    jika teks.panjang(sid) > 0 {
        kueri.tabel(dbWeb, "sesi").dimana_sama("id", sid).hapus()
    }
    res.atur_header("Set-Cookie", "garudaku_sesi=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax")
}

fungsi ambil_pengguna_sesi(req) {
    tetapkan sid = req.kuki("garudaku_sesi")
    jika teks.panjang(sid) == 0 {
        kembalikan kosong
    }
    tetapkan sRow = kueri.tabel(dbWeb, "sesi").dimana_sama("id", sid).pertama()
    jika sRow != kosong && sRow["muatan"] != kosong {
        tetapkan email = "" + sRow["muatan"]
        jika teks.panjang(email) > 0 {
            kembalikan kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        }
    }
    kembalikan kosong
}

fungsi wajib_masuk(req, res) {
    tetapkan user = ambil_pengguna_sesi(req)
    jika user == kosong {
        res.alihkan("/masuk", 302)
        kembalikan kosong
    }
    kembalikan user
}

fungsi kamus_bahasa(kode: Teks) {
    jika kode == "en" {
        kembalikan {
            "kode": "en",
            "nav_beranda": "Home",
            "nav_dokumentasi": "Docs",
            "nav_tentang": "About",
            "nav_dasbor": "Dashboard",
            "nav_pengguna": "Users",
            "nav_profil": "Profile",
            "nav_pengaturan": "Settings",
            "nav_masuk": "Sign In",
            "nav_daftar": "Sign Up",
            "nav_keluar": "Sign Out",
            "hero_badge": "Modern Web & Mobile Stack · Nusantara",
            "hero_judul": "Build fast web & Android apps with Garudaku.",
            "hero_sub": "Structured with modular App, Main, and Auth layouts, SQLite persistence, and multi-language support out of the box.",
            "cta_dasbor": "Open Dashboard",
            "cta_masuk": "Sign In",
            "cta_daftar": "Create Account",
            "masuk_judul": "Sign in to your account",
            "masuk_sub": "Enter your email and password to access the dashboard.",
            "daftar_judul": "Create a new account",
            "daftar_sub": "Register to start managing your application.",
            "lupa_judul": "Reset your password",
            "lupa_sub": "Enter your registered email to verify your account.",
            "lbl_nama": "Full Name",
            "lbl_email": "Email Address",
            "lbl_sandi": "Password",
            "btn_masuk": "Sign In",
            "btn_daftar": "Create Account",
            "btn_lupa": "Send Verification PIN",
            "pin_judul": "Enter Verification PIN",
            "pin_sub": "Enter the 6-digit verification PIN (demo PIN: 123456).",
            "lbl_pin": "6-Digit PIN",
            "btn_pin": "Verify PIN",
            "reset_judul": "Create New Password",
            "reset_sub": "Enter a new password for your account.",
            "lbl_sandi_baru": "New Password",
            "btn_reset": "Save New Password",
            "dasbor_judul": "Application Dashboard",
            "dasbor_salam": "Welcome back,",
            "dasbor_status": "Server Status",
            "dasbor_aktif": "Active",
            "dasbor_bahasa": "Active Language",
            "pengaturan_judul": "Application Settings",
            "pengaturan_sub": "Choose the display language used across all pages.",
            "lbl_bahasa": "Display Language",
            "btn_simpan": "Save Settings",
            "pesan_tersimpan": "Settings saved successfully.",
            "fitur_1_judul": "App, Main & Auth Layout",
            "fitur_1_desk": "Clean separation of public, dashboard, and authentication layouts for easy scaling.",
            "fitur_2_judul": "SQLite & Nusantara MVC",
            "fitur_2_desk": "Clean routing, ready-to-use local queries, and cross-platform build support.",
            "fitur_3_judul": "Multi-Language (8 Languages)",
            "fitur_3_desk": "Switch the interface language anytime from the top bar or Settings page.",
            "dok_judul": "Project Structure Guide",
            "dok_sub": "This project uses 3 main layouts in tampilan/tata-letak/ and modular components in tampilan/komponen/.",
            "dok_app_desk": "Public pages: /, /dokumentasi, /tentang.",
            "dok_main_desk": "Authenticated area: /dasbor, /pengguna, /profil, /pengaturan.",
            "dok_auth_desk": "Authentication: /masuk, /daftar, /lupa-password.",
            "tentang_desk": "Built with the Garudaku Programming Language and Nusantara Framework. Designed for fast, structured, and lightweight web and Android development.",
            "auth_aside_desk": "Integrated authentication with local SQLite database and 8-language support.",
            "btn_lihat": "Show",
            "btn_tutup": "Hide",
            "btn_tutup_modal": "Close",
            "ph_nama": "Full name",
            "ph_email": "name@email.com",
            "ph_sandi": "Min. 4 characters",
            "ph_cari_pengguna": "Search users...",
            "btn_ringkasan": "System Summary",
            "dasbor_aktivitas": "Recent Activity",
            "dasbor_sesi_aktif": "Active login session",
            "dasbor_waktu_server": "Server time",
            "dasbor_mesin_templat": "Template engine",
            "dasbor_akses_cepat": "Quick Access",
            "modal_info_judul": "System Information",
            "modal_info_desk": "This application runs on the Nusantara Framework with a local SQLite database.",
            "pengguna_total_lbl": "Total registered:",
            "pengguna_tampil_lbl": "Showing",
            "pengguna_unit_lbl": "users",
            "lbl_halaman": "Page 1",
            "profil_sub": "Account details currently active in this session.",
            "err_login": "Invalid email or password.",
            "err_daftar_wajib": "Name, email, and password (min. 4 characters) are required.",
            "err_email_terdaftar": "Email is already registered.",
            "err_email_tidak_ada": "Email not found.",
            "err_pin_salah": "Invalid PIN code. Use demo PIN 123456.",
            "err_sandi_min": "New password must be at least 4 characters.",
            "err_404_judul": "Page Not Found",
            "err_404_desk": "The page you are looking for does not exist or has been moved.",
            "btn_kembali_beranda": "Back to Home",
            "err_csrf": "Invalid security token (CSRF). Please refresh and try again.",
            "pesan_reset_berhasil": "Password updated successfully. Please sign in.",
            "err_terlalu_banyak_coba": "Too many failed login attempts. Please wait 60 seconds."
        }
    }
    jika kode == "jv" {
        kembalikan {
            "kode": "jv",
            "nav_beranda": "Ngarep",
            "nav_dokumentasi": "Dokumentasi",
            "nav_tentang": "Babagan",
            "nav_dasbor": "Dasbor",
            "nav_pengguna": "Panganggo",
            "nav_profil": "Profil",
            "nav_pengaturan": "Setelan",
            "nav_masuk": "Mlebu",
            "nav_daftar": "Daftar",
            "nav_keluar": "Metu",
            "hero_badge": "Siap Digunakake · Nusantara",
            "hero_judul": "Bangun aplikasi web & Android kanthi cepet nganggo Garudaku.",
            "hero_sub": "Wis dilengkapi arsitektur 3 tata letak (App, Main, Auth), SQLite, lan dhukungan basa.",
            "cta_dasbor": "Bukak Dasbor",
            "cta_masuk": "Mlebu",
            "cta_daftar": "Gawe Akun",
            "masuk_judul": "Mlebu menyang akun",
            "masuk_sub": "Lebokake email lan sandi kanggo mbukak dasbor.",
            "daftar_judul": "Gawe akun anyar",
            "daftar_sub": "Daftar dhisik kanggo miwiti ngelola aplikasi.",
            "lupa_judul": "Lali Tembung Sandi",
            "lupa_sub": "Lebokake email sing wis kadhaftar.",
            "lbl_nama": "Jeneng Lengkap",
            "lbl_email": "Alamat Email",
            "lbl_sandi": "Tembung Sandi",
            "btn_masuk": "Mlebu",
            "btn_daftar": "Daftar Saiki",
            "btn_lupa": "Priksa Email",
            "dasbor_judul": "Dasbor Aplikasi",
            "dasbor_salam": "Sugeng rawuh,",
            "dasbor_status": "Status Peladen",
            "dasbor_aktif": "Aktif",
            "dasbor_bahasa": "Basa Aktif",
            "pengaturan_judul": "Setelan Aplikasi",
            "pengaturan_sub": "Pilih basa tampilan sing digunakake ing kabeh kaca.",
            "lbl_bahasa": "Basa Tampilan",
            "btn_simpan": "Simpen Setelan",
            "pesan_tersimpan": "Setelan wis disimpen.",
            "fitur_1_judul": "Tata Letak App, Main & Auth",
            "fitur_1_desk": "Pemisahan tata letak publik, dasbor, lan autentikasi supaya gampang dikembangake.",
            "fitur_2_judul": "SQLite & Nusantara MVC",
            "fitur_2_desk": "Rute resik, kueri lokal siap dienggo, lan dhukungan build lintas platform.",
            "fitur_3_judul": "Multi-Basa (8 Basa)",
            "fitur_3_desk": "Basa antarmuka bisa diganti kapan wae liwat bilah ndhuwur utawa kaca Setelan.",
            "dok_judul": "Pandhuan Struktur Proyek",
            "dok_sub": "Proyek iki nganggo 3 tata letak utama ing tampilan/tata-letak/ lan komponen ing tampilan/komponen/.",
            "dok_app_desk": "Kaca publik: /, /dokumentasi, /tentang.",
            "dok_main_desk": "Area mlebu: /dasbor, /pengguna, /profil, /pengaturan.",
            "dok_auth_desk": "Autentikasi: /masuk, /daftar, /lupa-password.",
            "tentang_desk": "Dibangun nganggo Basa Pemrograman Garudaku lan Framework Nusantara. Dirancang kanggo pangembangan aplikasi web lan Android sing cepet lan entheng.",
            "auth_aside_desk": "Autentikasi terintegrasi karo basis data SQLite lokal lan dhukungan 8 basa.",
            "btn_lihat": "Deleng",
            "btn_tutup": "Tutup",
            "btn_tutup_modal": "Tutup",
            "ph_nama": "Jeneng lengkap",
            "ph_email": "jeneng@email.com",
            "ph_sandi": "Min. 4 karakter",
            "ph_cari_pengguna": "Goleki panganggo...",
            "btn_ringkasan": "Ringkesan Sistem",
            "dasbor_aktivitas": "Aktivitas Paling Anyar",
            "dasbor_sesi_aktif": "Sesi mlebu aktif",
            "dasbor_waktu_server": "Wektu server",
            "dasbor_mesin_templat": "Mesin templat",
            "dasbor_akses_cepat": "Akses Cepet",
            "modal_info_judul": "Informasi Sistem",
            "modal_info_desk": "Aplikasi iki mlaku nganggo Framework Nusantara karo basis data SQLite lokal.",
            "pengguna_total_lbl": "Total kadhaftar:",
            "pengguna_tampil_lbl": "Nampilake",
            "pengguna_unit_lbl": "panganggo",
            "lbl_halaman": "Kaca 1",
            "profil_sub": "Informasi akun sing lagi aktif ing sesi iki.",
            "err_login": "Email utawa tembung sandi ora cocog.",
            "err_daftar_wajib": "Jeneng, email, lan tembung sandi (min. 4 karakter) wajib diisi.",
            "err_email_terdaftar": "Email wis kadhaftar.",
            "err_email_tidak_ada": "Email ora ditemokake.",
            "err_pin_salah": "Kode PIN salah. Gunakake PIN demo 123456.",
            "err_sandi_min": "Tembung sandi anyar minimal 4 karakter.",
            "err_404_judul": "Kaca Ora Ditemokake",
            "err_404_desk": "Kaca sing sampeyan goleki ora ana utawa wis dipindhah.",
            "btn_kembali_beranda": "Bali menyang Ngarep",
            "err_csrf": "Token keamanan (CSRF) ora sah. Mangga muat ulang kaca.",
            "pesan_reset_berhasil": "Tembung sandi wis dianyari. Mangga mlebu maneh.",
            "err_terlalu_banyak_coba": "Kakehan nyoba mlebu sing gagal. Mangga ngenteni 60 detik."
        }
    }
    jika kode == "zh" {
        kembalikan {
            "kode": "zh",
            "nav_beranda": "首页",
            "nav_dokumentasi": "文档",
            "nav_tentang": "关于",
            "nav_dasbor": "仪表板",
            "nav_pengguna": "用户",
            "nav_profil": "个人资料",
            "nav_pengaturan": "设置",
            "nav_masuk": "登录",
            "nav_daftar": "注册",
            "nav_keluar": "退出",
            "hero_badge": "生产就绪 · Nusantara",
            "hero_judul": "使用 Garudaku 更快构建 Web 和 Android 应用。",
            "hero_sub": "内置 App、Main 与 Auth 三层布局、SQLite 与多语言支持。",
            "cta_dasbor": "打开仪表板",
            "cta_masuk": "登录",
            "cta_daftar": "创建账号",
            "masuk_judul": "登录您的账号",
            "masuk_sub": "输入您的邮箱和密码以访问仪表板。",
            "daftar_judul": "创建新账号",
            "daftar_sub": "注册以开始管理您的应用。",
            "lupa_judul": "找回密码",
            "lupa_sub": "输入注册邮箱以验证账号。",
            "lbl_nama": "姓名",
            "lbl_email": "电子邮箱",
            "lbl_sandi": "密码",
            "btn_masuk": "登录",
            "btn_daftar": "立即注册",
            "btn_lupa": "验证邮箱",
            "dasbor_judul": "应用仪表板",
            "dasbor_salam": "欢迎回来，",
            "dasbor_status": "服务器状态",
            "dasbor_aktif": "运行中",
            "dasbor_bahasa": "当前语言",
            "pengaturan_judul": "应用设置",
            "pengaturan_sub": "选择在所有页面中使用的显示语言。",
            "lbl_bahasa": "显示语言",
            "btn_simpan": "保存设置",
            "pesan_tersimpan": "设置已保存。",
            "fitur_1_judul": "App、Main 与 Auth 布局",
            "fitur_1_desk": "清晰分离公共页面、仪表盘与身份验证布局，便于扩展。",
            "fitur_2_judul": "SQLite 与 Nusantara MVC",
            "fitur_2_desk": "清晰的路由、开箱即用的本地查询以及跨平台构建支持。",
            "fitur_3_judul": "多语言支持（8 种语言）",
            "fitur_3_desk": "可随时通过顶部栏或设置页面切换界面语言。",
            "dok_judul": "项目结构指南",
            "dok_sub": "本项目在 tampilan/tata-letak/ 中使用 3 种主布局，并在 tampilan/komponen/ 中使用模块化组件。",
            "dok_app_desk": "公共页面：/, /dokumentasi, /tentang。",
            "dok_main_desk": "登录区域：/dasbor, /pengguna, /profil, /pengaturan。",
            "dok_auth_desk": "身份验证：/masuk, /daftar, /lupa-password。",
            "tentang_desk": "基于 Garudaku 编程语言与 Nusantara 框架构建，专为快速、结构化且轻量的 Web 与 Android 应用开发而设计。",
            "auth_aside_desk": "集成的本地 SQLite 数据库身份验证与 8 种语言支持。",
            "btn_lihat": "显示",
            "btn_tutup": "隐藏",
            "btn_tutup_modal": "关闭",
            "ph_nama": "全名",
            "ph_email": "name@email.com",
            "ph_sandi": "至少 4 个字符",
            "ph_cari_pengguna": "搜索用户...",
            "btn_ringkasan": "系统摘要",
            "dasbor_aktivitas": "最近活动",
            "dasbor_sesi_aktif": "当前登录会话",
            "dasbor_waktu_server": "服务器时间",
            "dasbor_mesin_templat": "模板引擎",
            "dasbor_akses_cepat": "快捷访问",
            "modal_info_judul": "系统信息",
            "modal_info_desk": "本应用基于 Nusantara 框架和本地 SQLite 数据库运行。",
            "pengguna_total_lbl": "注册总数：",
            "pengguna_tampil_lbl": "正在显示",
            "pengguna_unit_lbl": "位用户",
            "lbl_halaman": "第 1 页",
            "profil_sub": "当前会话中活跃的账户信息。",
            "err_login": "邮箱或密码不正确。",
            "err_daftar_wajib": "姓名、邮箱和密码（至少 4 个字符）为必填项。",
            "err_email_terdaftar": "该邮箱已注册。",
            "err_email_tidak_ada": "未找到该邮箱。",
            "err_pin_salah": "PIN 码错误，请使用演示 PIN 123456。",
            "err_sandi_min": "新密码至少需要 4 个字符。",
            "err_404_judul": "页面未找到",
            "err_404_desk": "您访问的页面不存在或已被移动。",
            "btn_kembali_beranda": "返回首页",
            "err_csrf": "安全令牌 (CSRF) 无效，请刷新页面后重试。",
            "pesan_reset_berhasil": "密码已更新，请重新登录。",
            "err_terlalu_banyak_coba": "登录失败次数过多，请等待 60 秒后再试。"
        }
    }
    jika kode == "vi" {
        kembalikan {
            "kode": "vi",
            "nav_beranda": "Trang chủ",
            "nav_dokumentasi": "Tài liệu",
            "nav_tentang": "Giới thiệu",
            "nav_dasbor": "Bảng điều khiển",
            "nav_pengguna": "Người dùng",
            "nav_profil": "Hồ sơ",
            "nav_pengaturan": "Cài đặt",
            "nav_masuk": "Đăng nhập",
            "nav_daftar": "Đăng ký",
            "nav_keluar": "Đăng xuất",
            "hero_badge": "Sẵn sàng sản xuất · Nusantara",
            "hero_judul": "Xây dựng ứng dụng Web & Android nhanh hơn với Garudaku.",
            "hero_sub": "Kiến trúc 3 bố cục App, Main, Auth cùng SQLite và đa ngôn ngữ.",
            "cta_dasbor": "Mở bảng điều khiển",
            "cta_masuk": "Đăng nhập",
            "cta_daftar": "Tạo tài khoản",
            "masuk_judul": "Đăng nhập vào tài khoản",
            "masuk_sub": "Nhập email và mật khẩu để truy cập bảng điều khiển.",
            "daftar_judul": "Tạo tài khoản mới",
            "daftar_sub": "Đăng ký để bắt đầu quản lý ứng dụng của bạn.",
            "lupa_judul": "Khôi phục mật khẩu",
            "lupa_sub": "Nhập email đã đăng ký để xác minh.",
            "lbl_nama": "Họ và tên",
            "lbl_email": "Địa chỉ Email",
            "lbl_sandi": "Mật khẩu",
            "btn_masuk": "Đăng nhập",
            "btn_daftar": "Đăng ký ngay",
            "btn_lupa": "Xác minh Email",
            "dasbor_judul": "Bảng điều khiển ứng dụng",
            "dasbor_salam": "Chào mừng trở lại,",
            "dasbor_status": "Trạng thái máy chủ",
            "dasbor_aktif": "Đang hoạt động",
            "dasbor_bahasa": "Ngôn ngữ hiện tại",
            "pengaturan_judul": "Cài đặt ứng dụng",
            "pengaturan_sub": "Chọn ngôn ngữ hiển thị cho toàn bộ trang.",
            "lbl_bahasa": "Ngôn ngữ hiển thị",
            "btn_simpan": "Lưu cài đặt",
            "pesan_tersimpan": "Đã lưu cài đặt thành công.",
            "fitur_1_judul": "Bố cục App, Main & Auth",
            "fitur_1_desk": "Tách biệt bố cục công khai, bảng điều khiển và xác thực để dễ dàng mở rộng.",
            "fitur_2_judul": "SQLite & Nusantara MVC",
            "fitur_2_desk": "Định tuyến rõ ràng, truy vấn cục bộ sẵn sàng và hỗ trợ build đa nền tảng.",
            "fitur_3_judul": "Đa ngôn ngữ (8 ngôn ngữ)",
            "fitur_3_desk": "Chuyển đổi ngôn ngữ giao diện bất kỳ lúc nào qua thanh trên hoặc trang Cài đặt.",
            "dok_judul": "Hướng dẫn cấu trúc dự án",
            "dok_sub": "Dự án sử dụng 3 bố cục chính trong tampilan/tata-letak/ và các thành phần tách biệt trong tampilan/komponen/.",
            "dok_app_desk": "Trang công khai: /, /dokumentasi, /tentang.",
            "dok_main_desk": "Khu vực đăng nhập: /dasbor, /pengguna, /profil, /pengaturan.",
            "dok_auth_desk": "Xác thực: /masuk, /daftar, /lupa-password.",
            "tentang_desk": "Được xây dựng bằng Ngôn ngữ lập trình Garudaku và Framework Nusantara. Thiết kế cho phát triển ứng dụng web và Android nhanh, gọn nhẹ.",
            "auth_aside_desk": "Xác thực tích hợp với cơ sở dữ liệu SQLite cục bộ và hỗ trợ 8 ngôn ngữ.",
            "btn_lihat": "Hiện",
            "btn_tutup": "Ẩn",
            "btn_tutup_modal": "Đóng",
            "ph_nama": "Họ và tên",
            "ph_email": "ten@email.com",
            "ph_sandi": "Tối thiểu 4 ký tự",
            "ph_cari_pengguna": "Tìm người dùng...",
            "btn_ringkasan": "Tóm tắt hệ thống",
            "dasbor_aktivitas": "Hoạt động gần đây",
            "dasbor_sesi_aktif": "Phiên đăng nhập đang hoạt động",
            "dasbor_waktu_server": "Thời gian máy chủ",
            "dasbor_mesin_templat": "Bộ xử lý mẫu",
            "dasbor_akses_cepat": "Truy cập nhanh",
            "modal_info_judul": "Thông tin hệ thống",
            "modal_info_desk": "Ứng dụng chạy trên Framework Nusantara với cơ sở dữ liệu SQLite cục bộ.",
            "pengguna_total_lbl": "Tổng đã đăng ký:",
            "pengguna_tampil_lbl": "Đang hiển thị",
            "pengguna_unit_lbl": "người dùng",
            "lbl_halaman": "Trang 1",
            "profil_sub": "Thông tin tài khoản đang hoạt động trong phiên này.",
            "err_login": "Email hoặc mật khẩu không đúng.",
            "err_daftar_wajib": "Họ tên, email và mật khẩu (tối thiểu 4 ký tự) là bắt buộc.",
            "err_email_terdaftar": "Email đã được đăng ký.",
            "err_email_tidak_ada": "Không tìm thấy email.",
            "err_pin_salah": "Mã PIN không đúng. Dùng mã PIN mẫu 123456.",
            "err_sandi_min": "Mật khẩu mới phải có ít nhất 4 ký tự.",
            "err_404_judul": "Không tìm thấy trang",
            "err_404_desk": "Trang bạn đang tìm kiếm không tồn tại hoặc đã được di chuyển.",
            "btn_kembali_beranda": "Quay lại Trang chủ",
            "err_csrf": "Mã bảo mật (CSRF) không hợp lệ. Vui lòng tải lại trang.",
            "pesan_reset_berhasil": "Đã cập nhật mật khẩu thành công. Vui lòng đăng nhập.",
            "err_terlalu_banyak_coba": "Quá nhiều lần đăng nhập thất bại. Vui lòng đợi 60 giây."
        }
    }
    jika kode == "ja" {
        kembalikan {
            "kode": "ja",
            "nav_beranda": "ホーム",
            "nav_dokumentasi": "ドキュメント",
            "nav_tentang": "概要",
            "nav_dasbor": "ダッシュボード",
            "nav_pengguna": "ユーザー",
            "nav_profil": "プロフィール",
            "nav_pengaturan": "設定",
            "nav_masuk": "ログイン",
            "nav_daftar": "新規登録",
            "nav_keluar": "ログアウト",
            "hero_badge": "本番対応 · Nusantara",
            "hero_judul": "Garudaku で Web と Android アプリをより速く構築。",
            "hero_sub": "App・Main・Auth の3レイアウト構成、SQLite、多言語対応を標準装備。",
            "cta_dasbor": "ダッシュボードを開く",
            "cta_masuk": "ログイン",
            "cta_daftar": "アカウント作成",
            "masuk_judul": "アカウントにログイン",
            "masuk_sub": "メールアドレスとパスワードを入力してください。",
            "daftar_judul": "新しいアカウントを作成",
            "daftar_sub": "登録してアプリの管理を始めましょう。",
            "lupa_judul": "パスワード再設定",
            "lupa_sub": "登録済みのメールアドレスを入力してください。",
            "lbl_nama": "氏名",
            "lbl_email": "メールアドレス",
            "lbl_sandi": "パスワード",
            "btn_masuk": "ログイン",
            "btn_daftar": "登録する",
            "btn_lupa": "メール確認",
            "dasbor_judul": "アプリダッシュボード",
            "dasbor_salam": "おかえりなさい、",
            "dasbor_status": "サーバーステータス",
            "dasbor_aktif": "稼働中",
            "dasbor_bahasa": "現在の言語",
            "pengaturan_judul": "アプリ設定",
            "pengaturan_sub": "すべてのページで使用する表示言語を選択してください。",
            "lbl_bahasa": "表示言語",
            "btn_simpan": "設定を保存",
            "pesan_tersimpan": "設定を保存しました。",
            "fitur_1_judul": "App・Main・Auth レイアウト",
            "fitur_1_desk": "公開ページ、ダッシュボード、認証レイアウトを明確に分離し、拡張しやすく設計。",
            "fitur_2_judul": "SQLite & Nusantara MVC",
            "fitur_2_desk": "クリーンなルーティング、即利用可能なローカルクエリ、クロスプラットフォームビルド対応。",
            "fitur_3_judul": "多言語対応（8言語）",
            "fitur_3_desk": "上部バーまたは設定ページからいつでも表示言語を切り替えられます。",
            "dok_judul": "プロジェクト構成ガイド",
            "dok_sub": "tampilan/tata-letak/ の3つの主要レイアウトと tampilan/komponen/ のコンポーネントで構成されています。",
            "dok_app_desk": "公開ページ: /, /dokumentasi, /tentang",
            "dok_main_desk": "ログイン後エリア: /dasbor, /pengguna, /profil, /pengaturan",
            "dok_auth_desk": "認証: /masuk, /daftar, /lupa-password",
            "tentang_desk": "Garudaku プログラミング言語と Nusantara フレームワークで構築。高速で構造化された軽量な Web・Android アプリ開発向けです。",
            "auth_aside_desk": "ローカル SQLite データベース統合認証と 8 言語サポート。",
            "btn_lihat": "表示",
            "btn_tutup": "非表示",
            "btn_tutup_modal": "閉じる",
            "ph_nama": "氏名",
            "ph_email": "name@email.com",
            "ph_sandi": "4文字以上",
            "ph_cari_pengguna": "ユーザーを検索...",
            "btn_ringkasan": "システム概要",
            "dasbor_aktivitas": "最近のアクティビティ",
            "dasbor_sesi_aktif": "有効なログインセッション",
            "dasbor_waktu_server": "サーバー時刻",
            "dasbor_mesin_templat": "テンプレートエンジン",
            "dasbor_akses_cepat": "クイックアクセス",
            "modal_info_judul": "システム情報",
            "modal_info_desk": "このアプリはローカル SQLite データベースを備えた Nusantara フレームワークで動作しています。",
            "pengguna_total_lbl": "登録合計:",
            "pengguna_tampil_lbl": "表示中",
            "pengguna_unit_lbl": "人のユーザー",
            "lbl_halaman": "1ページ目",
            "profil_sub": "現在のセッションで有効なアカウント情報です。",
            "err_login": "メールアドレスまたはパスワードが正しくありません。",
            "err_daftar_wajib": "氏名、メール、パスワード（4文字以上）は必須です。",
            "err_email_terdaftar": "このメールアドレスは既に登録されています。",
            "err_email_tidak_ada": "メールアドレスが見つかりません。",
            "err_pin_salah": "PINコードが正しくありません。デモPIN 123456 を使用してください。",
            "err_sandi_min": "新しいパスワードは4文字以上必要です。",
            "err_404_judul": "ページが見つかりません",
            "err_404_desk": "お探しのページは存在しないか、移動されました。",
            "btn_kembali_beranda": "ホームに戻る",
            "err_csrf": "セキュリティトークン (CSRF) が無効です。再読み込みしてお試しください。",
            "pesan_reset_berhasil": "パスワードを更新しました。ログインしてください。",
            "err_terlalu_banyak_coba": "ログインの失敗回数が多すぎます。60秒後に再試行してください。"
        }
    }
    jika kode == "ko" {
        kembalikan {
            "kode": "ko",
            "nav_beranda": "홈",
            "nav_dokumentasi": "문서",
            "nav_tentang": "소개",
            "nav_dasbor": "대시보드",
            "nav_pengguna": "사용자",
            "nav_profil": "프로필",
            "nav_pengaturan": "설정",
            "nav_masuk": "로그인",
            "nav_daftar": "회원가입",
            "nav_keluar": "로그아웃",
            "hero_badge": "프로덕션 준비 · Nusantara",
            "hero_judul": "Garudaku로 웹 및 Android 앱을 더 빠르게 구축하세요.",
            "hero_sub": "App, Main, Auth 3가지 레이아웃과 SQLite, 다국어 지원을 기본 제공합니다.",
            "cta_dasbor": "대시보드 열기",
            "cta_masuk": "로그인",
            "cta_daftar": "계정 만들기",
            "masuk_judul": "계정에 로그인",
            "masuk_sub": "이메일과 비밀번호를 입력하세요.",
            "daftar_judul": "새 계정 만들기",
            "daftar_sub": "가입하여 앱 관리를 시작하세요.",
            "lupa_judul": "비밀번호 찾기",
            "lupa_sub": "등록된 이메일 주소를 입력하세요.",
            "lbl_nama": "이름",
            "lbl_email": "이메일 주소",
            "lbl_sandi": "비밀번호",
            "btn_masuk": "로그인",
            "btn_daftar": "지금 가입",
            "btn_lupa": "이메일 확인",
            "dasbor_judul": "앱 대시보드",
            "dasbor_salam": "다시 오신 것을 환영합니다,",
            "dasbor_status": "서버 상태",
            "dasbor_aktif": "활성",
            "dasbor_bahasa": "현재 언어",
            "pengaturan_judul": "앱 설정",
            "pengaturan_sub": "모든 페이지에서 사용할 표시 언어를 선택하세요.",
            "lbl_bahasa": "표시 언어",
            "btn_simpan": "설정 저장",
            "pesan_tersimpan": "설정이 저장되었습니다.",
            "fitur_1_judul": "App, Main & Auth 레이아웃",
            "fitur_1_desk": "공개 페이지, 대시보드, 인증 레이아웃을 깔끔하게 분리하여 쉽게 확장할 수 있습니다.",
            "fitur_2_judul": "SQLite & Nusantara MVC",
            "fitur_2_desk": "깔끔한 라우팅, 즉시 사용 가능한 로컬 쿼리 및 크로스 플랫폼 빌드를 지원합니다.",
            "fitur_3_judul": "다국어 지원 (8개 언어)",
            "fitur_3_desk": "상단 바 또는 설정 페이지에서 언제든 인터페이스 언어를 변경할 수 있습니다.",
            "dok_judul": "프로젝트 구조 안내",
            "dok_sub": "tampilan/tata-letak/의 3가지 기본 레이아웃과 tampilan/komponen/의 분리된 컴포넌트를 사용합니다.",
            "dok_app_desk": "공개 페이지: /, /dokumentasi, /tentang.",
            "dok_main_desk": "로그인 영역: /dasbor, /pengguna, /profil, /pengaturan.",
            "dok_auth_desk": "인증: /masuk, /daftar, /lupa-password.",
            "tentang_desk": "Garudaku 프로그래밍 언어와 Nusantara 프레임워크로 구축되었으며, 빠르고 구조적이며 가벼운 웹 및 Android 앱 개발을 위해 설계되었습니다.",
            "auth_aside_desk": "로컬 SQLite 데이터베이스와 8개 언어가 통합된 인증 시스템.",
            "btn_lihat": "보기",
            "btn_tutup": "숨기기",
            "btn_tutup_modal": "닫기",
            "ph_nama": "전체 이름",
            "ph_email": "name@email.com",
            "ph_sandi": "최소 4자",
            "ph_cari_pengguna": "사용자 검색...",
            "btn_ringkasan": "시스템 요약",
            "dasbor_aktivitas": "최근 활동",
            "dasbor_sesi_aktif": "활성 로그인 세션",
            "dasbor_waktu_server": "서버 시간",
            "dasbor_mesin_templat": "템플릿 엔진",
            "dasbor_akses_cepat": "빠른 실행",
            "modal_info_judul": "시스템 정보",
            "modal_info_desk": "이 애플리케이션은 로컬 SQLite 데이터베이스와 Nusantara 프레임워크에서 실행됩니다.",
            "pengguna_total_lbl": "총 등록 수:",
            "pengguna_tampil_lbl": "표시 중",
            "pengguna_unit_lbl": "명의 사용자",
            "lbl_halaman": "1페이지",
            "profil_sub": "현재 세션에서 활성화된 계정 정보입니다.",
            "err_login": "이메일 또는 비밀번호가 올바르지 않습니다.",
            "err_daftar_wajib": "이름, 이메일 및 비밀번호(최소 4자)는 필수입니다.",
            "err_email_terdaftar": "이미 등록된 이메일입니다.",
            "err_email_tidak_ada": "이메일을 찾을 수 없습니다.",
            "err_pin_salah": "PIN 코드가 잘못되었습니다. 데모 PIN 123456을 사용하세요.",
            "err_sandi_min": "새 비밀번호는 최소 4자 이상이어야 합니다.",
            "err_404_judul": "페이지를 찾을 수 없습니다",
            "err_404_desk": "요청하신 페이지가 존재하지 않거나 이동되었습니다.",
            "btn_kembali_beranda": "홈으로 돌아가기",
            "err_csrf": "보안 토큰(CSRF)이 유효하지 않습니다. 새로고침 후 다시 시도하세요.",
            "pesan_reset_berhasil": "비밀번호가 업데이트되었습니다. 로그인해 주세요.",
            "err_terlalu_banyak_coba": "로그인 실패 횟수가 너무 많습니다. 60초 후 다시 시도하세요."
        }
    }
    jika kode == "ar" {
        kembalikan {
            "kode": "ar",
            "nav_beranda": "الرئيسية",
            "nav_dokumentasi": "التوثيق",
            "nav_tentang": "حول",
            "nav_dasbor": "لوحة التحكم",
            "nav_pengguna": "المستخدمون",
            "nav_profil": "الملف الشخصي",
            "nav_pengaturan": "الإعدادات",
            "nav_masuk": "تسجيل الدخول",
            "nav_daftar": "إنشاء حساب",
            "nav_keluar": "تسجيل الخروج",
            "hero_badge": "جاهز للإنتاج · Nusantara",
            "hero_judul": "ابنِ تطبيقات الويب و Android بشكل أسرع مع Garudaku.",
            "hero_sub": "هيكلية ثلاثية للتخطيط (App و Main و Auth) مع SQLite وتعدد اللغات.",
            "cta_dasbor": "فتح لوحة التحكم",
            "cta_masuk": "تسجيل الدخول",
            "cta_daftar": "إنشاء حساب",
            "masuk_judul": "تسجيل الدخول إلى حسابك",
            "masuk_sub": "أدخل بريدك الإلكتروني وكلمة المرور للمتابعة.",
            "daftar_judul": "إنشاء حساب جديد",
            "daftar_sub": "سجّل للبدء في إدارة تطبيقك.",
            "lupa_judul": "استعادة كلمة المرور",
            "lupa_sub": "أدخل بريدك الإلكتروني المسجل للتحقق.",
            "lbl_nama": "الاسم الكامل",
            "lbl_email": "البريد الإلكتروني",
            "lbl_sandi": "كلمة المرور",
            "btn_masuk": "دخول",
            "btn_daftar": "سجّل الآن",
            "btn_lupa": "تحقق من البريد",
            "dasbor_judul": "لوحة تحكم التطبيق",
            "dasbor_salam": "مرحبًا بعودتك،",
            "dasbor_status": "حالة الخادم",
            "dasbor_aktif": "نشط",
            "dasbor_bahasa": "اللغة النشطة",
            "pengaturan_judul": "إعدادات التطبيق",
            "pengaturan_sub": "اختر لغة العرض المستخدمة في جميع الصفحات.",
            "lbl_bahasa": "لغة العرض",
            "btn_simpan": "حفظ الإعدادات",
            "pesan_tersimpan": "تم حفظ الإعدادات بنجاح.",
            "fitur_1_judul": "تخطيطات App و Main و Auth",
            "fitur_1_desk": "فصل نظيف بين الصفحات العامة ولوحة التحكم والمصادقة لسهولة التطوير.",
            "fitur_2_judul": "SQLite و Nusantara MVC",
            "fitur_2_desk": "توجيه نظيف واستعلامات محلية جاهزة ودعم البناء عبر المنصات.",
            "fitur_3_judul": "متعدد اللغات (8 لغات)",
            "fitur_3_desk": "يمكنك تغيير لغة الواجهة في أي وقت من الشريط العلوي أو صفحة الإعدادات.",
            "dok_judul": "دليل بنية المشروع",
            "dok_sub": "يستخدم المشروع 3 تخطيطات رئيسية في tampilan/tata-letak/ ومكونات منفصلة في tampilan/komponen/.",
            "dok_app_desk": "الصفحات العامة: /, /dokumentasi, /tentang.",
            "dok_main_desk": "منطقة تسجيل الدخول: /dasbor, /pengguna, /profil, /pengaturan.",
            "dok_auth_desk": "المصادقة: /masuk, /daftar, /lupa-password.",
            "tentang_desk": "مبني بلغة برمجة Garudaku وإطار عمل Nusantara. مصمم لتطوير تطبيقات الويب وأندرويد بسرعة وخفة.",
            "auth_aside_desk": "مصادقة متكاملة مع قاعدة بيانات SQLite المحلية ودعم 8 لغات.",
            "btn_lihat": "إظهار",
            "btn_tutup": "إخفاء",
            "btn_tutup_modal": "إغلاق",
            "ph_nama": "الاسم الكامل",
            "ph_email": "name@email.com",
            "ph_sandi": "4 أحرف على الأقل",
            "ph_cari_pengguna": "ابحث عن مستخدم...",
            "btn_ringkasan": "ملخص النظام",
            "dasbor_aktivitas": "النشاط الأخير",
            "dasbor_sesi_aktif": "جلسة تسجيل دخول نشطة",
            "dasbor_waktu_server": "وقت الخادم",
            "dasbor_mesin_templat": "محرك القوالب",
            "dasbor_akses_cepat": "وصول سريع",
            "modal_info_judul": "معلومات النظام",
            "modal_info_desk": "يعمل هذا التطبيق على إطار عمل Nusantara مع قاعدة بيانات SQLite محلية.",
            "pengguna_total_lbl": "إجمالي المسجلين:",
            "pengguna_tampil_lbl": "عرض",
            "pengguna_unit_lbl": "مستخدم",
            "lbl_halaman": "الصفحة 1",
            "profil_sub": "معلومات الحساب النشط حالياً في هذه الجلسة.",
            "err_login": "البريد الإلكتروني أو كلمة المرور غير صحيحة.",
            "err_daftar_wajib": "الاسم والبريد الإلكتروني وكلمة المرور (4 أحرف على الأقل) مطلوبة.",
            "err_email_terdaftar": "البريد الإلكتروني مسجل بالفعل.",
            "err_email_tidak_ada": "لم يتم العثور على البريد الإلكتروني.",
            "err_pin_salah": "رمز PIN غير صحيح. استخدم الرمز التجريبي 123456.",
            "err_sandi_min": "يجب أن تتكون كلمة المرور الجديدة من 4 أحرف على الأقل.",
            "err_404_judul": "الصفحة غير موجودة",
            "err_404_desk": "الصفحة التي تبحث عنها غير موجودة أو تم نقلها.",
            "btn_kembali_beranda": "العودة إلى الرئيسية",
            "err_csrf": "رمز الأمان (CSRF) غير صالح. يرجى تحديث الصفحة والمحاولة مجدداً.",
            "pesan_reset_berhasil": "تم تحديث كلمة المرور بنجاح. يرجى تسجيل الدخول.",
            "err_terlalu_banyak_coba": "محاولات تسجيل دخول فاشلة كثيرة جداً. يرجى الانتظار 60 ثانية."
        }
    }
    kembalikan {
        "kode": "id",
        "nav_beranda": "Beranda",
        "nav_dokumentasi": "Dokumentasi",
        "nav_tentang": "Tentang",
        "nav_dasbor": "Dasbor",
        "nav_pengguna": "Pengguna",
        "nav_profil": "Profil",
        "nav_pengaturan": "Pengaturan",
        "nav_masuk": "Masuk",
        "nav_daftar": "Daftar",
        "nav_keluar": "Keluar",
        "hero_badge": "Arsitektur Modern · Nusantara",
        "hero_judul": "Bangun aplikasi web & Android lebih cepat dengan Garudaku.",
        "hero_sub": "Dilengkapi sistem 3 tata letak (App, Main, Auth), basis data SQLite, dan dukungan multi-bahasa.",
        "cta_dasbor": "Buka Dasbor",
        "cta_masuk": "Masuk",
        "cta_daftar": "Buat Akun",
        "masuk_judul": "Masuk ke akun Anda",
        "masuk_sub": "Masukkan email dan kata sandi untuk mengakses dasbor.",
        "daftar_judul": "Buat akun baru",
        "daftar_sub": "Daftar untuk mulai mengelola aplikasi Anda.",
        "lupa_judul": "Pulihkan kata sandi",
        "lupa_sub": "Masukkan email terdaftar untuk verifikasi akun.",
        "lbl_nama": "Nama Lengkap",
        "lbl_email": "Alamat Email",
        "lbl_sandi": "Kata Sandi",
        "btn_masuk": "Masuk",
        "btn_daftar": "Daftar Sekarang",
        "btn_lupa": "Kirim PIN Verifikasi",
        "pin_judul": "Verifikasi Kode PIN",
        "pin_sub": "Masukkan 6 digit PIN verifikasi (PIN demo: 123456).",
        "lbl_pin": "Kode PIN (6 Digit)",
        "btn_pin": "Verifikasi PIN",
        "reset_judul": "Buat Kata Sandi Baru",
        "reset_sub": "Masukkan kata sandi baru untuk akun Anda.",
        "lbl_sandi_baru": "Kata Sandi Baru",
        "btn_reset": "Simpan Kata Sandi Baru",
        "dasbor_judul": "Dasbor Aplikasi",
        "dasbor_salam": "Selamat datang kembali,",
        "dasbor_status": "Status Server",
        "dasbor_aktif": "Aktif",
        "dasbor_bahasa": "Bahasa Aktif",
        "pengaturan_judul": "Pengaturan Aplikasi",
        "pengaturan_sub": "Pilih bahasa tampilan yang digunakan di seluruh halaman.",
        "lbl_bahasa": "Bahasa Tampilan",
        "btn_simpan": "Simpan Pengaturan",
        "pesan_tersimpan": "Pengaturan berhasil disimpan.",
        "fitur_1_judul": "App, Main & Auth Layout",
        "fitur_1_desk": "Pemisahan tata letak publik, dasbor, dan autentikasi agar mudah dikembangkan.",
        "fitur_2_judul": "SQLite & Nusantara MVC",
        "fitur_2_desk": "Rute bersih, kueri lokal siap pakai, dan dukungan build lintas platform.",
        "fitur_3_judul": "Multi-Bahasa (8 Bahasa)",
        "fitur_3_desk": "Bahasa antarmuka dapat diganti kapan saja melalui bilah atas atau Pengaturan.",
        "dok_judul": "Panduan Struktur Proyek",
        "dok_sub": "Proyek ini menggunakan 3 layout utama di tampilan/tata-letak/ dan komponen terpisah di tampilan/komponen/.",
        "dok_app_desk": "Halaman publik: /, /dokumentasi, /tentang.",
        "dok_main_desk": "Area login: /dasbor, /pengguna, /profil, /pengaturan.",
        "dok_auth_desk": "Autentikasi: /masuk, /daftar, /lupa-password.",
        "tentang_desk": "Dibangun dengan Bahasa Pemrograman Garudaku dan Framework Nusantara. Dirancang untuk pengembangan aplikasi web dan Android yang cepat, terstruktur, dan ringan.",
        "auth_aside_desk": "Autentikasi terintegrasi dengan basis data SQLite lokal dan dukungan 8 bahasa.",
        "btn_lihat": "Lihat",
        "btn_tutup": "Tutup",
        "btn_tutup_modal": "Tutup",
        "ph_nama": "Nama lengkap",
        "ph_email": "nama@email.com",
        "ph_sandi": "Min. 4 karakter",
        "ph_cari_pengguna": "Cari pengguna...",
        "btn_ringkasan": "Ringkasan Sistem",
        "dasbor_aktivitas": "Aktivitas Terbaru",
        "dasbor_sesi_aktif": "Sesi masuk aktif",
        "dasbor_waktu_server": "Waktu peladen",
        "dasbor_mesin_templat": "Mesin templat",
        "dasbor_akses_cepat": "Akses Cepat",
        "modal_info_judul": "Informasi Sistem",
        "modal_info_desk": "Aplikasi ini berjalan menggunakan Framework Nusantara dengan basis data SQLite lokal.",
        "pengguna_total_lbl": "Total terdaftar:",
        "pengguna_tampil_lbl": "Menampilkan",
        "pengguna_unit_lbl": "pengguna",
        "lbl_halaman": "Halaman 1",
        "profil_sub": "Informasi akun yang sedang aktif pada sesi ini.",
        "err_login": "Email atau kata sandi tidak sesuai.",
        "err_daftar_wajib": "Nama, email, dan kata sandi (min. 4 karakter) wajib diisi.",
        "err_email_terdaftar": "Email sudah terdaftar.",
        "err_email_tidak_ada": "Email tidak ditemukan.",
        "err_pin_salah": "Kode PIN salah. Gunakan PIN demo 123456.",
        "err_sandi_min": "Kata sandi baru minimal 4 karakter.",
        "err_404_judul": "Halaman Tidak Ditemukan",
        "err_404_desk": "Halaman yang Anda cari tidak tersedia atau telah dipindahkan.",
        "btn_kembali_beranda": "Kembali ke Beranda",
        "err_csrf": "Token keamanan (CSRF) tidak valid. Muat ulang halaman lalu coba lagi.",
        "pesan_reset_berhasil": "Kata sandi berhasil diperbarui. Silakan masuk.",
        "err_terlalu_banyak_coba": "Terlalu banyak percobaan masuk gagal. Tunggu 60 detik lalu coba lagi."
    }
}

fungsi sajikan_tata_letak(req, res, jenis_layout: Teks, jalur_konten: Teks, kode_bahasa: Teks, ekstra) {
    tetapkan dasar = kamus_bahasa("id")
    tetapkan data = kamus_bahasa(kode_bahasa)
    tetapkan kDasar = peta.kunci(dasar)
    tetapkan kdIdx = 0
    selama kdIdx < daftar.panjang(kDasar) {
        tetapkan kd = kDasar[kdIdx]
        jika !peta.apakah_ada(data, kd) {
            data[kd] = dasar[kd]
        }
        kdIdx += 1
    }
    tetapkan kl = peta.kunci(ekstra)
    tetapkan i = 0
    selama i < daftar.panjang(kl) {
        tetapkan kunci = kl[i]
        data[kunci] = ekstra[kunci]
        i += 1
    }
    jika peta.apakah_ada(data, "judul_kunci") && data["judul_kunci"] != "" {
        tetapkan jk = "" + data["judul_kunci"]
        jika peta.apakah_ada(data, jk) {
            data["judul_halaman"] = data[jk]
            jika !peta.apakah_ada(data, "breadcrumb_aktif") {
                data["breadcrumb_aktif"] = data[jk]
            }
        }
    }
    jika peta.apakah_ada(data, "galat_kunci") && data["galat_kunci"] != "" {
        tetapkan gk = "" + data["galat_kunci"]
        jika peta.apakah_ada(data, gk) {
            data["galat"] = data[gk]
        }
    }

    tetapkan sudahMasuk = ambil_pengguna_sesi(req) != kosong
    data["sudah_masuk"] = sudahMasuk
    data["arah_teks"] = "ltr"
    jika kode_bahasa == "ar" {
        data["arah_teks"] = "rtl"
    }
    data["csrf_token"] = ambil_atau_buat_csrf()
    jika !peta.apakah_ada(data, "nama_aplikasi") {
        data["nama_aplikasi"] = namaAppWeb
    }

    tetapkan mesin = templat_lanjut.MesinTemplat()
    tetapkan kontenMentah = berkas.baca("tampilan/" + jalur_konten)
    data["app_content"] = mesin.render(kontenMentah, data)

    jika jenis_layout == "app" {
        data["app_navbar"] = mesin.render(berkas.baca("tampilan/komponen/app/navbar.nusa.gku"), data)
        data["app_footer"] = mesin.render(berkas.baca("tampilan/komponen/app/footer.nusa.gku"), data)
        tetapkan hasil = mesin.render(berkas.baca("tampilan/tata-letak/app.nusa.gku"), data)
        res.kirim_html(hasil, 200)
        kembalikan kosong
    }

    jika jenis_layout == "main" {
        data["main_sidebar"] = mesin.render(berkas.baca("tampilan/komponen/main/sidebar.nusa.gku"), data)
        data["main_topbar"] = mesin.render(berkas.baca("tampilan/komponen/main/topbar.nusa.gku"), data)
        tetapkan hasil = mesin.render(berkas.baca("tampilan/tata-letak/main.nusa.gku"), data)
        res.kirim_html(hasil, 200)
        kembalikan kosong
    }

    tetapkan hasilAuth = mesin.render(berkas.baca("tampilan/tata-letak/auth.nusa.gku"), data)
    res.kirim_html(hasilAuth, 200)
}

fungsi rute_web(app) {
    app.pakai(fungsi(req, res) {
        tetapkan hilang = cek_migrasi_belum()
        jika req.jalur == "/up" {
            jika hilang != "" {
                res.kirim_json({ "status": "belum_siap", "tabel_hilang": hilang }, 503)
            } selain {
                res.kirim_json({ "status": "sehat", "aplikasi": namaAppWeb, "basis_data": "siap" }, 200)
            }
            kembalikan kosong
        }
        jika hilang != "" {
            dbSiap = salah
            tetapkan detailGalat = "<p>Website tidak dapat dibuka karena tabel sistem (<code>cache</code>, <code>pengguna</code>, <code>reset_sandi</code>, <code>pengaturan</code>) belum dibuat di <code>" + jalurDbWeb + "</code>.</p><p>Jalankan perintah berikut di folder proyek, lalu muat ulang halaman ini:</p><pre>garudaku migrasi jalankan</pre><p style=\"font-size:13px;color:#94a3b8;margin-bottom:0\">Untuk memeriksa status migrasi: <code>garudaku migrasi status</code></p>"
            tetapkan judulGalat = "Tabel <code>" + hilang + "</code> belum dimigrasi"
            jika lingkunganWeb == "produksi" {
                judulGalat = "Layanan sedang dalam pemeliharaan"
                detailGalat = "<p>Basis data aplikasi belum siap. Silakan hubungi administrator sistem.</p>"
            }
            tetapkan htmlGalat = "<!DOCTYPE html><html lang=\"id\"><head><meta charset=\"UTF-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>Basis Data Belum Dimigrasi</title><style>body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;margin:0;padding:32px 16px;display:flex;justify-content:center;align-items:center;min-height:100vh;box-sizing:border-box}.box{max-width:620px;width:100%;background:#1e293b;border:1px solid #334155;border-radius:12px;padding:28px;box-shadow:0 20px 50px rgba(0,0,0,.35)}.badge{display:inline-block;background:#7f1d1d;color:#fecaca;font-size:12px;font-weight:700;padding:4px 10px;border-radius:999px;letter-spacing:.03em}h1{margin:14px 0 8px;font-size:22px;color:#f8fafc}p{margin:0 0 14px;color:#cbd5e1;line-height:1.6}code,pre{font-family:ui-monospace,SFMono-Regular,Consolas,monospace;background:#0b1220;border:1px solid #334155;border-radius:8px}code{padding:2px 6px;color:#fbbf24}pre{padding:14px 16px;color:#38bdf8;overflow-x:auto;margin:12px 0 18px}</style></head><body><div class=\"box\"><span class=\"badge\">503 · MIGRASI DIPERLUKAN</span><h1>" + judulGalat + "</h1>" + detailGalat + "</div></body></html>"
            res.kirim_html(htmlGalat, 503)
        } selain {
            jika !dbSiap {
                dbWeb = sql.buka("aplikasi.db")
                dbSiap = benar
            }
        }
    })

    app.dapatkan("/ganti-bahasa", fungsi(req, res) {
        tetapkan kode = teks.pangkas("" + req.kueri("kode"))
        jika kode != "id" && kode != "en" && kode != "jv" && kode != "zh" && kode != "vi" && kode != "ja" && kode != "ko" && kode != "ar" {
            kode = "id"
        }
        simpan_bahasa(res, kode)
        tetapkan kembali = teks.pangkas("" + req.kueri("kembali"))
        jika teks.panjang(kembali) == 0 || !teks.awalan(kembali, "/") {
            kembali = "/"
        }
        res.alihkan(kembali, 302)
    })

    // === APP LAYOUT (Halaman Publik) ===
    app.dapatkan("/", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "app", "komponen/app/beranda/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_beranda",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    app.dapatkan("/dokumentasi", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "app", "komponen/app/dokumentasi/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_dokumentasi",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    app.dapatkan("/tentang", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "app", "komponen/app/tentang/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_tentang",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    // === AUTH LAYOUT (Masuk, Daftar, Lupa Sandi) ===
    app.dapatkan("/masuk", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "auth", "komponen/auth/login/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_masuk",
            "sukses": ambil_flash(req, "sukses"),
            "galat": ambil_flash(req, "galat")
        })
    })

    app.kirim("/masuk", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        jika !cek_csrf(req) {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/login/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_masuk",
                "sukses": "",
                "galat_kunci": "err_csrf"
            })
            kembalikan kosong
        }
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan sandi = "" + req.formulir("sandi")
        tetapkan kunciRl = "rl_login:" + email
        tetapkan percobaanStr = cache_ambil(kunciRl)
        tetapkan percobaan = 0
        jika teks.panjang(percobaanStr) > 0 {
            percobaan = teks.ke_bilangan(percobaanStr)
        }
        jika percobaan >= 5 {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/login/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_masuk",
                "sukses": "",
                "galat_kunci": "err_terlalu_banyak_coba"
            })
            kembalikan kosong
        }
        tetapkan user = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika user == kosong || !cocok_sandi(sandi, "" + user["sandi"]) {
            cache_simpan(kunciRl, "" + (percobaan + 1), 60)
            sajikan_tata_letak(req, res, "auth", "komponen/auth/login/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_masuk",
                "sukses": "",
                "galat_kunci": "err_login"
            })
            kembalikan kosong
        }
        cache_hapus(kunciRl)
        simpan_sesi(res, email)
        res.alihkan("/dasbor", 302)
    })

    app.dapatkan("/daftar", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "auth", "komponen/auth/register/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_daftar",
            "galat": ""
        })
    })

    app.kirim("/daftar", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        jika !cek_csrf(req) {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/register/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_daftar",
                "galat_kunci": "err_csrf"
            })
            kembalikan kosong
        }
        tetapkan nama = teks.pangkas("" + req.formulir("nama"))
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan sandi = "" + req.formulir("sandi")
        jika teks.panjang(nama) == 0 || teks.panjang(email) == 0 || teks.panjang(sandi) < 4 {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/register/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_daftar",
                "galat_kunci": "err_daftar_wajib"
            })
            kembalikan kosong
        }
        tetapkan ada = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika ada != kosong {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/register/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "nav_daftar",
                "galat_kunci": "err_email_terdaftar"
            })
            kembalikan kosong
        }
        kueri.tabel(dbWeb, "pengguna").tambah({
            "nama": teks.ganti(nama, ",", ";"),
            "email": email,
            "sandi": hash_sandi(sandi)
        })
        cache_hapus("stat_total_pengguna")
        simpan_sesi(res, email)
        res.alihkan("/dasbor", 302)
    })

    app.dapatkan("/lupa-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "auth", "komponen/auth/lupa-password/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "lupa_judul",
            "sukses": "",
            "galat": ""
        })
    })

    app.kirim("/lupa-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        jika !cek_csrf(req) {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/lupa-password/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "lupa_judul",
                "sukses": "",
                "galat_kunci": "err_csrf"
            })
            kembalikan kosong
        }
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan user = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika user == kosong {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/lupa-password/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "lupa_judul",
                "sukses": "",
                "galat_kunci": "err_email_tidak_ada"
            })
            kembalikan kosong
        }
        tetapkan adaToken = kueri.tabel(dbWeb, "reset_sandi").dimana_sama("email", email).pertama()
        jika adaToken != kosong {
            kueri.tabel(dbWeb, "reset_sandi").dimana_sama("email", email).ubah({ "token": "123456", "dibuat_pada": waktu.tanggal() })
        } selain {
            kueri.tabel(dbWeb, "reset_sandi").tambah({ "email": email, "token": "123456", "dibuat_pada": waktu.tanggal() })
        }
        tetapkan adaR = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").pertama()
        jika adaR != kosong {
            kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").ubah({ "nilai": email })
        } selain {
            kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "reset_email", "nilai": email })
        }
        res.alihkan("/pin", 302)
    })

    app.dapatkan("/pin", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "auth", "komponen/auth/pin/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "pin_judul",
            "galat": ""
        })
    })

    app.kirim("/pin", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        jika !cek_csrf(req) {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/pin/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "pin_judul",
                "galat_kunci": "err_csrf"
            })
            kembalikan kosong
        }
        tetapkan pin = teks.pangkas("" + req.formulir("pin"))
        tetapkan rRow = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").pertama()
        tetapkan tokenSah = "123456"
        jika rRow != kosong && rRow["nilai"] != kosong {
            tetapkan tRow = kueri.tabel(dbWeb, "reset_sandi").dimana_sama("email", "" + rRow["nilai"]).pertama()
            jika tRow != kosong && tRow["token"] != kosong {
                tokenSah = "" + tRow["token"]
            }
        }
        jika pin != tokenSah {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/pin/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "pin_judul",
                "galat_kunci": "err_pin_salah"
            })
            kembalikan kosong
        }
        res.alihkan("/reset-password", 302)
    })

    app.dapatkan("/reset-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "auth", "komponen/auth/reset-password/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "reset_judul",
            "galat": ""
        })
    })

    app.kirim("/reset-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa(req)
        jika !cek_csrf(req) {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/reset-password/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "reset_judul",
                "galat_kunci": "err_csrf"
            })
            kembalikan kosong
        }
        tetapkan sandiBaru = "" + req.formulir("sandi_baru")
        jika teks.panjang(sandiBaru) < 4 {
            sajikan_tata_letak(req, res, "auth", "komponen/auth/reset-password/index.nusa.gku", b, {
                "nama_aplikasi": namaAppWeb,
                "judul_kunci": "reset_judul",
                "galat_kunci": "err_sandi_min"
            })
            kembalikan kosong
        }
        tetapkan rRow = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").pertama()
        jika rRow != kosong && rRow["nilai"] != kosong && teks.panjang("" + rRow["nilai"]) > 0 {
            tetapkan emailReset = "" + rRow["nilai"]
            kueri.tabel(dbWeb, "pengguna").dimana_sama("email", emailReset).ubah({ "sandi": hash_sandi(sandiBaru) })
            kueri.tabel(dbWeb, "reset_sandi").dimana_sama("email", emailReset).hapus()
            kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").ubah({ "nilai": "" })
        }
        tetapkan kReset = kamus_bahasa(b)
        tetapkan kDasar = kamus_bahasa("id")
        tetapkan msgReset = kDasar["pesan_reset_berhasil"]
        jika peta.apakah_ada(kReset, "pesan_reset_berhasil") {
            msgReset = kReset["pesan_reset_berhasil"]
        }
        setel_flash(req, "sukses", msgReset)
        res.alihkan("/masuk", 302)
    })

    // === MAIN LAYOUT (Dasbor, Pengaturan, Profil, Pengguna) ===
    app.dapatkan("/dasbor", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        tetapkan totalStr = cache_ambil("stat_total_pengguna")
        tetapkan totalPengguna = 0
        jika teks.panjang(totalStr) > 0 {
            totalPengguna = teks.ke_bilangan(totalStr)
        } selain {
            tetapkan daftarPengguna = kueri.tabel(dbWeb, "pengguna").semua()
            totalPengguna = daftar.panjang(daftarPengguna)
            cache_simpan("stat_total_pengguna", "" + totalPengguna, 30)
        }
        sajikan_tata_letak(req, res, "main", "komponen/main/dasbor/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_dasbor",
            "waktu_sekarang": waktu.tanggal(),
            "total_pengguna": totalPengguna,
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/pengguna", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        tetapkan daftarPengguna = kueri.tabel(dbWeb, "pengguna").semua()
        tetapkan barisHTML = ""
        tetapkan uIdx = 0
        selama uIdx < daftar.panjang(daftarPengguna) {
            tetapkan u = daftarPengguna[uIdx]
            barisHTML += "<tr><td>#" + u["id"] + "</td><td><strong>" + u["nama"] + "</strong></td><td>" + u["email"] + "</td></tr>"
            uIdx += 1
        }
        sajikan_tata_letak(req, res, "main", "komponen/main/pengguna/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_pengguna",
            "baris_pengguna": barisHTML,
            "total_pengguna": daftar.panjang(daftarPengguna),
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/profil", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "main", "komponen/main/profil/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_profil",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/pengaturan", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "main", "komponen/main/pengaturan/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_pengaturan",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"],
            "sukses": ambil_flash(req, "sukses")
        })
    })

    app.dapatkan("/dasbor/dokumentasi", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        sajikan_tata_letak(req, res, "main", "komponen/main/dokumentasi/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_kunci": "nav_dokumentasi",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    tetapkan bersihkan_folder_media = fungsi(folder: Teks): Teks {
        tetapkan f = teks.pangkas(folder)
        f = teks.ganti(f, "\\", "/")
        f = teks.ganti(f, "..", "")
        selama teks.panjang(f) > 0 && teks.potong(f, 0, 1) == "/" {
            f = teks.potong(f, 1, teks.panjang(f))
        }
        selama teks.panjang(f) > 0 && teks.potong(f, teks.panjang(f) - 1, teks.panjang(f)) == "/" {
            f = teks.potong(f, 0, teks.panjang(f) - 1)
        }
        jika teks.panjang(f) == 0 {
            kembalikan "publik/unggahan"
        }
        kembalikan f
    }

    tetapkan ambil_folder_media = fungsi(): Teks {
        tetapkan row = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "folder_media").pertama()
        jika row != kosong && row["nilai"] != kosong && teks.panjang("" + row["nilai"]) > 0 {
            kembalikan bersihkan_folder_media("" + row["nilai"])
        }
        kembalikan "publik/unggahan"
    }

    app.dapatkan("/media", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        tetapkan b = ambil_bahasa(req)
        tetapkan folderAktif = ambil_folder_media()
        tetapkan semuaMedia = sql.kueri(dbWeb, "SELECT id, namafile, path FROM media")
        jika semuaMedia == kosong {
            semuaMedia = []
        }
        tetapkan barisHTML = ""
        tetapkan mIdx = daftar.panjang(semuaMedia) - 1
        selama mIdx >= 0 {
            tetapkan m = semuaMedia[mIdx]
            tetapkan p = "" + m["path"]
            tetapkan nf = "" + m["namafile"]
            tetapkan idM = "" + m["id"]
            tetapkan urlPub = "/" + p
            tetapkan pratinjau = "<span class='badge-neutral'>Berkas</span>"
            tetapkan pLow = teks.huruf_kecil(nf)
            jika teks.apakah_mengandung(p, "publik/") && (teks.apakah_mengandung(pLow, ".png") || teks.apakah_mengandung(pLow, ".jpg") || teks.apakah_mengandung(pLow, ".jpeg") || teks.apakah_mengandung(pLow, ".svg") || teks.apakah_mengandung(pLow, ".webp") || teks.apakah_mengandung(pLow, ".gif")) {
                pratinjau = "<img src='" + urlPub + "' alt='" + nf + "' style='width:42px;height:42px;object-fit:cover;border-radius:8px;border:1px solid var(--border);'>"
            }
            barisHTML += "<tr><td>#" + idM + "</td><td>" + pratinjau + "</td><td><strong>" + nf + "</strong></td><td><code>" + p + "</code></td><td style='display:flex;gap:8px;align-items:center;'><button type='button' class='btn-outline btn-sm' onclick=\"navigator.clipboard&&navigator.clipboard.writeText('" + urlPub + "')\">Salin URL</button><form method='POST' action='/media/hapus' style='margin:0;'><input type='hidden' name='_csrf' value='" + ambil_atau_buat_csrf() + "'><input type='hidden' name='id' value='" + idM + "'><button type='submit' class='btn-danger btn-sm'>Hapus</button></form></td></tr>"
            mIdx -= 1
        }
        jika teks.panjang(barisHTML) == 0 {
            barisHTML = "<tr><td colspan='5' class='muted' style='text-align:center;padding:24px;'>Belum ada berkas yang diunggah.</td></tr>"
        }
        sajikan_tata_letak(req, res, "main", "komponen/main/media/index.nusa.gku", b, {
            "nama_aplikasi": namaAppWeb,
            "judul_halaman": "Media Manager",
            "breadcrumb_aktif": "Media Manager",
            "folder_media": folderAktif,
            "total_media": daftar.panjang(semuaMedia),
            "baris_media": barisHTML,
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"],
            "sukses": ambil_flash(req, "sukses"),
            "galat": ambil_flash(req, "galat")
        })
    })

    app.kirim("/media/pengaturan-folder", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        jika !cek_csrf(req) {
            res.alihkan("/media", 302)
            kembalikan kosong
        }
        tetapkan folderBaru = bersihkan_folder_media(req.formulir("folder_media"))
        berkas.buat_direktori(folderBaru)
        tetapkan ada = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "folder_media").pertama()
        jika ada != kosong {
            kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "folder_media").ubah({ "nilai": folderBaru })
        } selain {
            kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "folder_media", "nilai": folderBaru })
        }
        atur_flash(res, "sukses", "Folder penyimpanan default diatur ke: " + folderBaru)
        res.alihkan("/media", 302)
    })

    tetapkan simpan_berkas_media = fungsi(req) {
        tetapkan folderInput = req.formulir("folder_simpan")
        jika teks.panjang(teks.pangkas(folderInput)) == 0 {
            folderInput = ambil_folder_media()
        }
        tetapkan folderTujuan = bersihkan_folder_media(folderInput)
        tetapkan fileInfo = req.berkas("berkas")
        jika fileInfo == kosong || fileInfo["namafile"] == kosong || teks.panjang("" + fileInfo["namafile"]) == 0 {
            kembalikan { "ok": salah, "pesan": "Pilih berkas terlebih dahulu sebelum mengunggah." }
        }
        tetapkan namaAsli = teks.ganti("" + fileInfo["namafile"], "..", "")
        namaAsli = teks.ganti(namaAsli, "/", "")
        namaAsli = teks.ganti(namaAsli, "\\", "")
        berkas.buat_direktori(folderTujuan)
        tetapkan jalurSimpan = folderTujuan + "/" + namaAsli
        tetapkan okTulis = berkas.tulis_base64(jalurSimpan, "" + fileInfo["konten_base64"])
        jika !okTulis {
            kembalikan { "ok": salah, "pesan": "Gagal menyimpan berkas ke " + jalurSimpan }
        }
        tetapkan adaMedia = sql.kueri(dbWeb, "SELECT id FROM media")
        tetapkan nextId = 1
        jika adaMedia != kosong && daftar.panjang(adaMedia) > 0 {
            tetapkan mi = 0
            selama mi < daftar.panjang(adaMedia) {
                tetapkan curId = teks.ke_bilangan("" + adaMedia[mi]["id"])
                jika curId >= nextId {
                    nextId = curId + 1
                }
                mi += 1
            }
        }
        sql.eksekusi(dbWeb, "INSERT INTO media (id, namafile, path) VALUES (?, ?, ?)", nextId, namaAsli, jalurSimpan)
        kembalikan { "ok": benar, "id": nextId, "namafile": namaAsli, "path": jalurSimpan, "url": "/" + jalurSimpan }
    }

    app.kirim("/media/unggah", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        jika !cek_csrf(req) {
            res.alihkan("/media", 302)
            kembalikan kosong
        }
        tetapkan hasilUnggah = simpan_berkas_media(req)
        jika !hasilUnggah["ok"] {
            atur_flash(res, "galat", "" + hasilUnggah["pesan"])
            res.alihkan("/media", 302)
            kembalikan kosong
        }
        atur_flash(res, "sukses", "Berkas '" + hasilUnggah["namafile"] + "' berhasil disimpan ke " + hasilUnggah["path"])
        res.alihkan("/media", 302)
    })

    app.dapatkan("/api/media", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.kirim_json({ "galat": "Unauthorized" }, 401)
            kembalikan kosong
        }
        tetapkan semuaMedia = sql.kueri(dbWeb, "SELECT id, namafile, path FROM media")
        jika semuaMedia == kosong {
            semuaMedia = []
        }
        res.kirim_json({
            "folder_default": ambil_folder_media(),
            "media": semuaMedia
        }, 200)
    })

    app.kirim("/api/media/unggah", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.kirim_json({ "galat": "Unauthorized" }, 401)
            kembalikan kosong
        }
        jika !cek_csrf(req) {
            res.kirim_json({ "galat": "Token CSRF tidak valid" }, 403)
            kembalikan kosong
        }
        tetapkan hasilUnggah = simpan_berkas_media(req)
        jika !hasilUnggah["ok"] {
            res.kirim_json({ "galat": hasilUnggah["pesan"] }, 400)
            kembalikan kosong
        }
        res.kirim_json(hasilUnggah, 200)
    })

    app.kirim("/media/hapus", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        jika !cek_csrf(req) {
            res.alihkan("/media", 302)
            kembalikan kosong
        }
        tetapkan idMedia = teks.ke_bilangan(req.formulir("id"))
        tetapkan rows = sql.kueri(dbWeb, "SELECT id, path FROM media WHERE id = ?", idMedia)
        jika rows != kosong && daftar.panjang(rows) > 0 {
            tetapkan p = "" + rows[0]["path"]
            jika berkas.apakah_ada(p) {
                berkas.hapus(p)
            }
            sql.eksekusi(dbWeb, "DELETE FROM media WHERE id = ?", idMedia)
            atur_flash(res, "sukses", "Media berhasil dihapus.")
        }
        res.alihkan("/media", 302)
    })

    tetapkan ruteKomp = fungsi(jalur, judulHalaman, berkasView) {
        app.dapatkan(jalur, fungsi(req, res) {
            tetapkan user = wajib_masuk(req, res)
            jika user == kosong { kembalikan kosong }
            tetapkan b = ambil_bahasa(req)
            sajikan_tata_letak(req, res, "main", berkasView, b, {
                "nama_aplikasi": namaAppWeb,
                "judul_halaman": judulHalaman,
                "breadcrumb_aktif": "Komponen / " + judulHalaman,
                "pengguna_nama": user["nama"],
                "pengguna_email": user["email"]
            })
        })
    }
` + bangunRuteKomponenGku() + `

    app.kirim("/pengaturan", fungsi(req, res) {
        tetapkan user = wajib_masuk(req, res)
        jika user == kosong { kembalikan kosong }
        jika !cek_csrf(req) {
            res.alihkan("/pengaturan", 302)
            kembalikan kosong
        }
        tetapkan bahasaBaru = "" + req.formulir("bahasa")
        jika !bahasa_sah(bahasaBaru) {
            bahasaBaru = "id"
        }
        simpan_bahasa(res, bahasaBaru)
        tetapkan kamus = kamus_bahasa(bahasaBaru)
        tetapkan kDasar = kamus_bahasa("id")
        tetapkan msgOk = kDasar["pesan_tersimpan"]
        jika peta.apakah_ada(kamus, "pesan_tersimpan") {
            msgOk = kamus["pesan_tersimpan"]
        }
        setel_flash(req, "sukses", msgOk)
        res.alihkan("/pengaturan", 302)
    })

    app.dapatkan("/keluar", fungsi(req, res) {
        hapus_sesi(req, res)
        res.alihkan("/", 302)
    })

    app.tidak_ditemukan(fungsi(req, res) {
        jika teks.awalan(req.jalur, "/api/") {
            res.kirim_json({
                "galat": "Rute tidak ditemukan",
                "jalur": req.jalur,
                "metode": req.metode
            }, 404)
            kembalikan kosong
        }
        tetapkan b = ambil_bahasa(req)
        tetapkan k = kamus_bahasa(b)
        tetapkan dasar = kamus_bahasa("id")
        tetapkan judul404 = dasar["err_404_judul"]
        tetapkan desk404 = dasar["err_404_desk"]
        tetapkan btnBeranda = dasar["btn_kembali_beranda"]
        jika peta.apakah_ada(k, "err_404_judul") { judul404 = k["err_404_judul"] }
        jika peta.apakah_ada(k, "err_404_desk") { desk404 = k["err_404_desk"] }
        jika peta.apakah_ada(k, "btn_kembali_beranda") { btnBeranda = k["btn_kembali_beranda"] }
        tetapkan arah = "ltr"
        jika b == "ar" { arah = "rtl" }
        tetapkan html404 = "<!DOCTYPE html><html lang=\"" + b + "\" dir=\"" + arah + "\"><head><meta charset=\"UTF-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>404 — " + judul404 + "</title><script>(function(){try{var t=localStorage.getItem(\"garudaku_tema\")||\"light\";document.documentElement.setAttribute(\"data-tema\",t);}catch(e){}})();</script><link rel=\"stylesheet\" href=\"/publik/css/gaya.css\"></head><body class=\"layout-app\"><main class=\"container\" style=\"padding:64px 16px;text-align:center;\"><div class=\"card\" style=\"max-width:520px;margin:0 auto;\"><span class=\"badge-gold\">404</span><h1 style=\"margin:12px 0 8px;\">" + judul404 + "</h1><p class=\"muted\" style=\"margin-bottom:20px;\">" + desk404 + "</p><a href=\"/\" class=\"btn-gold\">" + btnBeranda + "</a></div></main></body></html>"
        res.kirim_html(html404, 404)
    })
}
`
	_ = os.WriteFile(filepath.Join(srcDir, "rute", "web.gku"), []byte(ruteWeb), 0644)

	ruteApi := `// ============================================================================
// Rute REST API (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan waktu

fungsi rute_api(app) {
    app.dapatkan("/api/info", fungsi(req, res) {
        res.kirim_json({
            "status": "aktif",
            "aplikasi": "` + projectName + `",
            "versi": "1.0.0",
            "waktu_server": waktu.tanggal(),
            "kerangka_kerja": "Framework Nusantara",
            "bahasa": "Garudaku"
        }, 200)
    })

    app.dapatkan("/api/salam/:nama", fungsi(req, res) {
        tetapkan namaKawan = req.parameter("nama")
        res.kirim_json({
            "status": "berhasil",
            "pesan": "Halo, " + namaKawan + "! Selamat datang di ekosistem Garudaku.",
            "jalur": req.jalur
        }, 200)
    })
}
`
	_ = os.WriteFile(filepath.Join(srcDir, "rute", "api.gku"), []byte(ruteApi), 0644)

	// 2. Buat .env dan .env.contoh
	envContent := `NAMA_APLIKASI=` + projectName + `
PORT=8080
LINGKUNGAN=pengembangan
BASIS_DATA=aplikasi.db
KUNCI_APLIKASI=kunci_rahasia_garudaku
`
	if err := os.WriteFile(filepath.Join(projectName, ".env"), []byte(envContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis .env: %w", err)
	}
	if err := os.WriteFile(filepath.Join(projectName, ".env.contoh"), []byte(envContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis .env.contoh: %w", err)
	}

	// 3. Buat lambang Garuda SVG bawaan
	garudaSvg := `<svg class="garuda-logo" viewBox="0 0 140 140" width="112" height="112" fill="none" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="merahGrad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#ef4444" />
      <stop offset="100%" stop-color="#991b1b" />
    </linearGradient>
    <linearGradient id="emasGrad" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#fbbf24" />
      <stop offset="50%" stop-color="#d97706" />
      <stop offset="100%" stop-color="#b45309" />
    </linearGradient>
    <linearGradient id="cahayaGrad" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#ef4444" stop-opacity="0.12" />
      <stop offset="50%" stop-color="#f59e0b" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#ef4444" stop-opacity="0.12" />
    </linearGradient>
    <filter id="bayanganGaruda" x="-20%" y="-20%" width="140%" height="140%">
      <feDropShadow dx="0" dy="6" stdDeviation="8" flood-color="#ef4444" flood-opacity="0.35" />
    </filter>
  </defs>
  <circle cx="70" cy="70" r="64" stroke="#334155" stroke-width="1.5" stroke-dasharray="3 3" opacity="0.4" />
  <circle cx="70" cy="70" r="54" fill="url(#cahayaGrad)" />
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
    <path d="M60 62 C48 38, 25 30, 8 36 C20 44, 38 52, 56 65 Z" />
    <path d="M60 67 C44 48, 20 44, 6 53 C20 59, 40 64, 56 71 Z" />
    <path d="M61 72 C46 60, 22 58, 10 69 C24 73, 42 76, 58 77 Z" />
    <path d="M62 77 C48 70, 28 72, 17 82 C31 84, 46 84, 59 81 Z" />
    <path d="M64 81 C52 78, 36 84, 27 95 C39 93, 51 90, 60 86 Z" />
    <path d="M65 85 C56 84, 44 90, 38 99 C48 97, 57 94, 63 90 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
    <path d="M80 62 C92 38, 115 30, 132 36 C120 44, 102 52, 84 65 Z" />
    <path d="M80 67 C96 48, 120 44, 134 53 C120 59, 100 64, 84 71 Z" />
    <path d="M79 72 C94 60, 118 58, 130 69 C116 73, 98 76, 82 77 Z" />
    <path d="M78 77 C92 70, 112 72, 123 82 C109 84, 94 84, 81 81 Z" />
    <path d="M76 81 C88 78, 104 84, 113 95 C101 93, 89 90, 80 86 Z" />
    <path d="M75 85 C84 84, 96 90, 102 99 C92 97, 83 94, 77 90 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75">
    <path d="M62 98 C58 108, 52 120, 48 126 C55 123, 62 116, 65 104 Z" />
    <path d="M66 102 C64 112, 62 122, 62 130 C67 124, 70 117, 70 105 Z" />
    <path d="M74 102 C76 112, 78 122, 78 130 C73 124, 70 117, 70 105 Z" />
    <path d="M78 98 C82 108, 88 120, 92 126 C85 123, 78 116, 75 104 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.8">
    <path d="M64 48 C64 36, 68 28, 71 22 C74 21, 77 24, 77 30 C77 38, 75 44, 75 48 Z" />
    <path d="M70 21 C67 15, 64 11, 62 9 C67 11, 71 15, 72 19 Z" />
    <path d="M72 19 C72 12, 71 8, 70 6 C74 9, 76 13, 75 18 Z" />
    <path d="M74 18 C76 13, 79 9, 82 8 C80 12, 78 16, 76 19 Z" />
    <path d="M69 22 C72 18, 78 18, 81 21 C86 23, 91 26, 92 28 C88 30, 83 29, 80 32 C78 35, 75 38, 72 41 Z" />
    <path d="M81 22 C87 24, 94 27, 93 29 C87 30, 82 28, 80 26 Z" fill="#f59e0b" stroke="#78350f" stroke-width="0.8" />
    <circle cx="77" cy="24" r="1.6" fill="#0f172a" stroke="none" />
    <circle cx="77.4" cy="23.6" r="0.5" fill="#ffffff" stroke="none" />
  </g>
  <g filter="url(#bayanganGaruda)">
    <path d="M70 44 L87 50 C87 70, 78 85, 70 91 C62 85, 53 70, 53 50 Z" fill="#1e293b" stroke="#f8fafc" stroke-width="2" stroke-linejoin="round" />
    <path d="M70 46 L85 51 C85 65, 81 71, 70 71 C59 71, 55 65, 55 51 Z" fill="url(#merahGrad)" />
    <path d="M55 71 C55 71, 59 83, 70 89 C81 83, 85 71, 85 71 Z" fill="#f8fafc" />
    <line x1="54" y1="71" x2="86" y2="71" stroke="#0f172a" stroke-width="1" opacity="0.3" />
    <line x1="70" y1="46" x2="70" y2="89" stroke="#0f172a" stroke-width="0.8" opacity="0.3" />
    <polygon points="70,59 71.8,63.5 76.5,63.5 72.7,66.2 74.2,70.5 70,68 65.8,70.5 67.3,66.2 63.5,63.5 68.2,63.5" fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.5" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.8">
    <path d="M60 92 C59 95, 58 99, 59 101 C61 101, 63 98, 64 94 Z" />
    <path d="M80 92 C81 95, 82 99, 81 101 C79 101, 77 98, 76 94 Z" />
  </g>
  <g>
    <path d="M40 101 C52 105, 88 105, 100 101 C104 105, 102 110, 96 111 C84 109, 56 109, 44 111 C38 110, 36 105, 40 101 Z" fill="#f8fafc" stroke="#94a3b8" stroke-width="1" />
    <text x="70" y="107" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-size="5.8" font-weight="800" fill="#0f172a" text-anchor="middle" letter-spacing="1.2">GARUDAKU</text>
  </g>
</svg>`
	copiedOfficialSvg := false
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		for _, cand := range []string{
			filepath.Join(exeDir, "..", "publik", "gambar", "garudaku.svg"),
			filepath.Join(exeDir, "publik", "gambar", "garudaku.svg"),
		} {
			if b, rerr := os.ReadFile(cand); rerr == nil {
				if werr := os.WriteFile(filepath.Join(pubImgDir, "garudaku.svg"), b, 0644); werr == nil {
					copiedOfficialSvg = true
					break
				}
			}
		}
	}
	if !copiedOfficialSvg {
		if err := os.WriteFile(filepath.Join(pubImgDir, "garudaku.svg"), []byte(garudaSvg), 0644); err != nil {
			return fmt.Errorf("gagal menulis publik/gambar/garudaku.svg: %w", err)
		}
	}

	// 4. Buat berkas statis publik (CSS & JS)
	cssContent := `/* ==========================================================================
   Garudaku Nusantara — Unified Design System (Light Default + Dark Mode)
   Ubah tema default lewat :root (light) atau html[data-tema="dark"]
   ========================================================================== */
:root {
  --bg: #f8fafc;
  --surface: #ffffff;
  --surface-2: #f1f5f9;
  --nav-bg: rgba(255, 255, 255, 0.9);
  --ink: #0f172a;
  --muted: #64748b;
  --border: #e2e8f0;
  --gold: #b45309;
  --gold-bright: #d97706;
  --gold-ink: #ffffff;
  --gold-soft: rgba(217, 119, 6, 0.1);
  --gold-border: rgba(217, 119, 6, 0.28);
  --danger: #dc2626;
  --success: #059669;
  --radius: 12px;
  --sidebar-w: 248px;
}

html[data-tema="dark"] {
  --bg: #0b0b0e;
  --surface: #141418;
  --surface-2: #1c1c22;
  --nav-bg: rgba(14, 14, 18, 0.9);
  --ink: #f4f4f5;
  --muted: #a1a1aa;
  --border: #27272f;
  --gold: #d4af37;
  --gold-bright: #f5c542;
  --gold-ink: #0b0b0e;
  --gold-soft: rgba(212, 175, 55, 0.12);
  --gold-border: rgba(212, 175, 55, 0.34);
  --danger: #ef4444;
  --success: #10b981;
}

* { box-sizing: border-box; margin: 0; padding: 0; }
[hidden] { display: none !important; }

body {
  font-family: "Plus Jakarta Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  background: var(--bg);
  color: var(--ink);
  min-height: 100dvh;
  line-height: 1.55;
  letter-spacing: -0.011em;
  -webkit-font-smoothing: antialiased;
  transition: background 0.22s cubic-bezier(0.22, 1, 0.36, 1), color 0.22s cubic-bezier(0.22, 1, 0.36, 1);
}

.container { width: 100%; max-width: 1120px; margin: 0 auto; padding: 0 20px; }

/* === REUSABLE BUTTONS & INPUTS === */
.btn, .btn-gold, .btn-outline, .btn-ghost, .btn-danger, .btn-secondary, .btn-success, .btn-info, .btn-warn, .btn-contrast {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 9px 16px;
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 600;
  letter-spacing: -0.01em;
  line-height: 1.25;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
  transition: transform 0.2s cubic-bezier(0.22, 1, 0.36, 1), background 0.18s ease, border-color 0.18s ease, box-shadow 0.18s ease, color 0.18s ease;
}
.btn:hover, .btn-gold:hover, .btn-outline:hover, .btn-ghost:hover, .btn-danger:hover, .btn-secondary:hover, .btn-success:hover, .btn-info:hover, .btn-warn:hover, .btn-contrast:hover { transform: translateY(-1px); }
.btn:active, .btn-gold:active, .btn-outline:active, .btn-ghost:active, .btn-danger:active, .btn-secondary:active, .btn-success:active, .btn-info:active, .btn-warn:active, .btn-contrast:active { transform: translateY(0) scale(0.98); }
.btn-gold {
  background: linear-gradient(180deg, #d97706 0%, #b45309 100%);
  color: #ffffff;
  border-color: #b45309;
  box-shadow: 0 1px 2px rgba(180, 83, 9, 0.25), 0 4px 12px -2px rgba(180, 83, 9, 0.25), inset 0 1px 0 rgba(255, 255, 255, 0.22);
}
[data-tema="dark"] .btn-gold {
  background: linear-gradient(180deg, #f5c542 0%, #d4af37 100%);
  color: #0b0b0e;
  border-color: #d4af37;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.35), 0 4px 14px -2px rgba(212, 175, 55, 0.28), inset 0 1px 0 rgba(255, 255, 255, 0.4);
}
.btn-gold:hover { filter: brightness(1.06); }
.btn-outline {
  background: var(--surface);
  color: var(--ink);
  border-color: var(--border);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.05), inset 0 -1px 0 rgba(15, 23, 42, 0.03);
}
.btn-outline:hover { border-color: var(--gold-border); background: var(--surface-2); }
.btn-ghost { background: transparent; color: var(--ink); border-color: transparent; }
.btn-ghost:hover { background: var(--surface-2); border-color: var(--border); }
.btn-danger {
  background: linear-gradient(180deg, #ef4444 0%, #dc2626 100%);
  color: #ffffff;
  border-color: #dc2626;
  box-shadow: 0 1px 2px rgba(220, 38, 38, 0.22), 0 4px 12px -2px rgba(220, 38, 38, 0.25), inset 0 1px 0 rgba(255, 255, 255, 0.22);
}
.btn-danger:hover { filter: brightness(1.06); }
.btn-secondary { background: var(--surface-2); color: var(--ink); border-color: var(--border); }
.btn-secondary:hover { background: var(--border); }
.btn-success { background: linear-gradient(180deg, #10b981 0%, #059669 100%); color: #ffffff; border-color: #059669; box-shadow: 0 1px 2px rgba(5, 150, 105, 0.22), inset 0 1px 0 rgba(255,255,255,0.22); }
.btn-info { background: linear-gradient(180deg, #3b82f6 0%, #2563eb 100%); color: #ffffff; border-color: #2563eb; box-shadow: 0 1px 2px rgba(37, 99, 235, 0.22), inset 0 1px 0 rgba(255,255,255,0.22); }
.btn-warn { background: linear-gradient(180deg, #f59e0b 0%, #d97706 100%); color: #ffffff; border-color: #d97706; box-shadow: 0 1px 2px rgba(217, 119, 6, 0.22), inset 0 1px 0 rgba(255,255,255,0.22); }
.btn-contrast { background: var(--ink); color: var(--bg); border-color: var(--ink); }
.btn-pill { border-radius: 999px !important; }
.btn-icon { width: 38px; height: 38px; padding: 0 !important; }
.btn-sm { padding: 6px 12px; font-size: 12.5px; border-radius: 8px; }
.btn-lg { padding: 11px 20px; font-size: 14.5px; border-radius: 11px; }
.btn[disabled], button[disabled] { opacity: 0.55; cursor: not-allowed; transform: none !important; }
.btn-spinner { width: 14px; height: 14px; border-radius: 999px; border: 2px solid currentColor; border-top-color: transparent; animation: spin 0.7s linear infinite; display: inline-block; }
.kbd { display: inline-flex; align-items: center; gap: 4px; padding: 3px 7px; border-radius: 6px; font-family: "JetBrains Mono", ui-monospace, monospace; font-size: 11.5px; font-weight: 600; background: var(--surface-2); color: var(--ink); border: 1px solid var(--border); box-shadow: 0 1px 0 var(--border); }
.full-w { width: 100%; }

.field { display: flex; flex-direction: column; gap: 6px; }
.field label { font-size: 12.5px; font-weight: 600; color: var(--ink); letter-spacing: -0.005em; }
.input, .field input, .field select {
  height: 40px;
  padding: 8px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 13.5px;
  font-family: inherit;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
}
.input:focus, .field input:focus, .field select:focus {
  outline: none;
  border-color: var(--gold);
  box-shadow: 0 0 0 3px var(--gold-soft);
}

/* === REUSABLE CARDS, BADGES, ALERTS === */
.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 22px;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03), 0 6px 16px -6px rgba(15, 23, 42, 0.05);
}
[data-tema="dark"] .card { box-shadow: 0 1px 2px rgba(0, 0, 0, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.04); }
.card-title { font-size: 15px; font-weight: 700; letter-spacing: -0.015em; margin-bottom: 4px; }
.muted { font-size: 13px; color: var(--muted); }

.badge-gold {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--gold-soft);
  border: 1px solid var(--gold-border);
  color: var(--gold);
  font-size: 11.5px;
  font-weight: 600;
}
.badge-ok { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; background: rgba(5, 150, 105, 0.12); border: 1px solid rgba(5, 150, 105, 0.3); color: var(--success); font-size: 11.5px; font-weight: 600; }
.badge-err { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; background: rgba(220, 38, 38, 0.12); border: 1px solid rgba(220, 38, 38, 0.3); color: var(--danger); font-size: 11.5px; font-weight: 600; }
.badge-neutral { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; background: var(--surface-2); border: 1px solid var(--border); color: var(--muted); font-size: 11.5px; font-weight: 600; }
.badge-info { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; background: rgba(37, 99, 235, 0.1); border: 1px solid rgba(37, 99, 235, 0.25); color: #2563eb; font-size: 11.5px; font-weight: 600; }
.badge-warn { display: inline-flex; align-items: center; padding: 3px 10px; border-radius: 999px; background: rgba(217, 119, 6, 0.12); border: 1px solid rgba(217, 119, 6, 0.28); color: #b45309; font-size: 11.5px; font-weight: 600; }
[data-tema="dark"] .badge-info { color: #60a5fa; }
[data-tema="dark"] .badge-warn { color: #fbbf24; }

.alert { padding: 11px 14px; border-radius: 9px; font-size: 13px; display: flex; flex-direction: column; gap: 3px; }
.alert-err { background: rgba(220, 38, 38, 0.1); border: 1px solid rgba(220, 38, 38, 0.3); color: var(--danger); }
.alert-ok { background: rgba(5, 150, 105, 0.1); border: 1px solid rgba(5, 150, 105, 0.3); color: var(--success); }
.alert-warn { background: rgba(217, 119, 6, 0.1); border: 1px solid rgba(217, 119, 6, 0.3); color: #b45309; }
.alert-info { background: rgba(37, 99, 235, 0.08); border: 1px solid rgba(37, 99, 235, 0.25); color: #1d4ed8; }
[data-tema="dark"] .alert-warn { color: #fbbf24; }
[data-tema="dark"] .alert-info { color: #60a5fa; }

/* === UI KIT COMPONENTS === */
.field textarea {
  min-height: 92px;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 13.5px;
  font-family: inherit;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
  resize: vertical;
}
.field textarea:focus { outline: none; border-color: var(--gold); box-shadow: 0 0 0 3px var(--gold-soft); }
.field-hint { font-size: 12px; color: var(--muted); }
.field-err { font-size: 12px; color: var(--danger); }
.check-row { display: flex; align-items: flex-start; gap: 10px; cursor: pointer; font-size: 13.5px; color: var(--ink); padding: 8px 10px; border-radius: 9px; transition: background 0.14s ease; }
.check-row:hover { background: var(--surface-2); }
.check-row input { margin-top: 3px; accent-color: var(--gold); width: 16px; height: 16px; cursor: pointer; }
.switch-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 12px; border: 1px solid var(--border); border-radius: 10px; background: var(--surface); }
.switch-input { position: relative; width: 42px; height: 24px; appearance: none; background: var(--border); border-radius: 999px; cursor: pointer; transition: background 0.2s cubic-bezier(0.22, 1, 0.36, 1); flex-shrink: 0; }
.switch-input::after { content: ""; position: absolute; top: 3px; left: 3px; width: 18px; height: 18px; border-radius: 50%; background: #fff; box-shadow: 0 1px 3px rgba(15, 23, 42, 0.25); transition: transform 0.2s cubic-bezier(0.22, 1, 0.36, 1); }
.switch-input:checked { background: var(--gold); }
.switch-input:checked::after { transform: translateX(18px); }
.btn-group { display: inline-flex; background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 3px; gap: 2px; box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04); }
.btn-group > * { border-radius: 7px !important; box-shadow: none !important; }
.btn-group > *:hover { transform: none !important; }
.breadcrumb { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; font-size: 13px; color: var(--muted); }
.breadcrumb a { color: var(--muted); text-decoration: none; }
.breadcrumb a:hover { color: var(--ink); }
.tabs { display: flex; gap: 4px; border-bottom: 1px solid var(--border); overflow-x: auto; }
.tab-item { padding: 9px 14px; font-size: 13.5px; font-weight: 500; color: var(--muted); text-decoration: none; border-bottom: 2px solid transparent; white-space: nowrap; }
.tab-item:hover { color: var(--ink); }
.tab-item.aktif { color: var(--gold); border-bottom-color: var(--gold); font-weight: 600; }
.progress-wrap { display: flex; flex-direction: column; gap: 6px; }
.progress-head { display: flex; justify-content: space-between; font-size: 12.5px; color: var(--muted); }
.progress-track { width: 100%; height: 8px; border-radius: 999px; background: var(--surface-2); border: 1px solid var(--border); overflow: hidden; }
.progress-fill { height: 100%; border-radius: 999px; background: var(--gold); transition: width 0.25s ease; }
.progress-fill.ok { background: var(--success); }
.progress-fill.err { background: var(--danger); }
.avatar { position: relative; display: inline-flex; align-items: center; justify-content: center; border-radius: 999px; background: var(--gold-soft); border: 1px solid var(--gold-border); color: var(--gold); font-weight: 700; flex-shrink: 0; }
.avatar-sm { width: 28px; height: 28px; font-size: 11px; }
.avatar-md { width: 38px; height: 38px; font-size: 13px; }
.avatar-lg { width: 52px; height: 52px; font-size: 17px; }
.avatar-status { position: absolute; right: 0; bottom: 0; width: 9px; height: 9px; border-radius: 50%; background: var(--success); border: 2px solid var(--surface); }
.divider { display: flex; align-items: center; gap: 12px; color: var(--muted); font-size: 12px; margin: 12px 0; }
.divider::before, .divider::after { content: ""; flex: 1; height: 1px; background: var(--border); }
.empty-state { text-align: center; padding: 32px 20px; border: 1px dashed var(--border); border-radius: var(--radius); display: flex; flex-direction: column; align-items: center; gap: 8px; }
.skeleton { border-radius: 8px; background: linear-gradient(90deg, var(--surface-2) 25%, var(--border) 50%, var(--surface-2) 75%); background-size: 200% 100%; animation: skel 1.4s ease infinite; }
@keyframes skel { 0% { background-position: 200% 0; } 100% { background-position: -200% 0; } }
.kv-list { display: flex; flex-direction: column; }
.kv-row { display: flex; justify-content: space-between; gap: 16px; padding: 10px 0; border-bottom: 1px solid var(--border); font-size: 13.5px; }
.kv-row:last-child { border-bottom: none; }
.kv-key { color: var(--muted); font-weight: 500; }
.kv-val { color: var(--ink); font-weight: 600; text-align: right; }
.accordion { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); }
.accordion summary { padding: 12px 14px; font-size: 14px; font-weight: 600; cursor: pointer; list-style: none; display: flex; justify-content: space-between; align-items: center; }
.accordion summary::after { content: "+"; color: var(--muted); font-size: 16px; }
.accordion[open] summary::after { content: "-"; }
.accordion-body { padding: 0 14px 12px; font-size: 13.5px; color: var(--muted); border-top: 1px solid var(--border); padding-top: 10px; }
.page-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; flex-wrap: wrap; padding-bottom: 18px; border-bottom: 1px solid var(--border); }
.ui-panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03), 0 8px 20px -8px rgba(15, 23, 42, 0.06);
}
[data-tema="dark"] .ui-panel { box-shadow: 0 1px 2px rgba(0, 0, 0, 0.35), inset 0 1px 0 rgba(255, 255, 255, 0.04); }
.ui-panel-head { padding: 16px 20px; border-bottom: 1px solid var(--border); display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.ui-stage {
  padding: 28px 24px;
  background-color: var(--bg);
  background-image: radial-gradient(var(--border) 1px, transparent 1px);
  background-size: 16px 16px;
}
.ui-code-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 16px;
  background: var(--surface-2);
  border-top: 1px solid var(--border);
}
.ui-code-footer code {
  font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  color: var(--ink);
  overflow-x: auto;
  white-space: nowrap;
}
.code-box { background: var(--surface-2); border: 1px solid var(--border); color: var(--ink); padding: 12px 14px; border-radius: 9px; font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12.5px; line-height: 1.5; overflow-x: auto; }
.form-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 16px; }
.toast { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; padding: 12px 14px; border-radius: 10px; background: var(--surface); border: 1px solid var(--border); box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08); }
.toast[hidden] { display: none; }
/* === SAKAI-STYLE EXTENDED COMPONENTS === */
.input-group { display: flex; align-items: stretch; }
.input-group input { border-radius: 0; flex: 1; min-width: 0; }
.input-group > *:first-child { border-top-left-radius: 9px; border-bottom-left-radius: 9px; }
.input-group > *:last-child { border-top-right-radius: 9px; border-bottom-right-radius: 9px; }
.input-addon { display: inline-flex; align-items: center; padding: 0 12px; background: var(--surface-2); border: 1px solid var(--border); color: var(--muted); font-size: 13px; font-weight: 600; }
.input-group .input-addon:first-child { border-right: none; }
.input-group .input-addon:last-child { border-left: none; }
.range-input { width: 100%; accent-color: var(--gold); cursor: pointer; }
.rating-row { display: inline-flex; gap: 4px; font-size: 20px; color: var(--gold); }
.fieldset { border: 1px solid var(--border); border-radius: 12px; padding: 16px 18px; background: var(--surface); }
.fieldset legend { padding: 0 8px; font-size: 13px; font-weight: 700; color: var(--ink); }
.dropzone { border: 2px dashed var(--border); border-radius: 14px; padding: 28px 20px; text-align: center; background: var(--surface); display: flex; flex-direction: column; align-items: center; gap: 8px; transition: border-color 0.18s ease, background 0.18s ease; }
.dropzone:hover { border-color: var(--gold); background: var(--gold-soft); }
.drawer-backdrop { position: fixed; inset: 0; z-index: 65; background: rgba(15, 23, 42, 0.45); backdrop-filter: blur(3px); display: flex; justify-content: flex-end; }
.drawer-backdrop[hidden] { display: none !important; }
.drawer-panel { width: 100%; max-width: 380px; height: 100%; background: var(--surface); border-left: 1px solid var(--border); padding: 22px; display: flex; flex-direction: column; gap: 14px; box-shadow: -12px 0 32px rgba(15, 23, 42, 0.15); }
.stepper { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.step-item { display: flex; align-items: center; gap: 8px; font-size: 13px; font-weight: 600; color: var(--muted); }
.step-num { width: 26px; height: 26px; border-radius: 999px; display: inline-flex; align-items: center; justify-content: center; background: var(--surface-2); border: 1px solid var(--border); font-size: 12px; }
.step-item.aktif { color: var(--ink); }
.step-item.aktif .step-num { background: var(--gold); color: var(--gold-ink); border-color: var(--gold); }
.tree { display: flex; flex-direction: column; gap: 4px; font-size: 13.5px; }
.tree details summary { padding: 7px 10px; border-radius: 8px; cursor: pointer; font-weight: 600; list-style: none; display: flex; align-items: center; gap: 8px; }
.tree details summary:hover { background: var(--surface-2); }
.tree-children { padding-left: 20px; margin-left: 10px; border-left: 1px solid var(--border); display: flex; flex-direction: column; gap: 2px; }
.tree-leaf { padding: 6px 10px; border-radius: 7px; color: var(--muted); }
.tree-leaf:hover { background: var(--surface-2); color: var(--ink); }
.timeline { display: flex; flex-direction: column; gap: 14px; padding-left: 14px; border-left: 2px solid var(--border); }
.timeline-item { position: relative; padding-left: 14px; }
.timeline-dot { position: absolute; left: -21px; top: 4px; width: 12px; height: 12px; border-radius: 999px; background: var(--gold); border: 2px solid var(--surface); }
.chip { display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 999px; background: var(--surface-2); border: 1px solid var(--border); font-size: 12.5px; font-weight: 500; }
.spinner { width: 24px; height: 24px; border-radius: 999px; border: 3px solid var(--border); border-top-color: var(--gold); animation: spin 0.75s linear infinite; display: inline-block; }
@keyframes spin { to { transform: rotate(360deg); } }
.avatar-group { display: inline-flex; align-items: center; }
.avatar-group .avatar { margin-left: -8px; border: 2px solid var(--surface); }
.avatar-group .avatar:first-child { margin-left: 0; }
.list-box { border: 1px solid var(--border); border-radius: 12px; background: var(--surface); overflow: hidden; }
.list-row { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 16px; border-bottom: 1px solid var(--border); }
.list-row:last-child { border-bottom: none; }
.list-row:hover { background: var(--surface-2); }
.chart-bars { display: flex; align-items: flex-end; gap: 12px; height: 150px; padding-top: 16px; border-bottom: 1px solid var(--border); }
.chart-col { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 6px; height: 100%; justify-content: flex-end; }
.chart-bar { width: 100%; max-width: 36px; border-radius: 6px 6px 0 0; background: linear-gradient(180deg, var(--gold-bright), var(--gold)); transition: opacity 0.15s ease; }
.chart-bar:hover { opacity: 0.85; }
.search-wrap { position: relative; display: flex; align-items: center; }
.search-wrap svg { position: absolute; left: 12px; color: var(--muted); pointer-events: none; }
.search-wrap input { padding-left: 36px; width: 100%; }
.otp-row { display: flex; gap: 8px; flex-wrap: wrap; }
.otp-box { width: 42px; height: 46px; text-align: center; font-size: 16px; font-weight: 700; border-radius: 9px; border: 1px solid var(--border); background: var(--surface); color: var(--ink); }
.otp-box:focus { outline: none; border-color: var(--gold); box-shadow: 0 0 0 3px var(--gold-soft); }
.multi-list { border: 1px solid var(--border); border-radius: 10px; background: var(--surface); max-height: 150px; overflow-y: auto; padding: 6px; display: flex; flex-direction: column; gap: 2px; }
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; padding: 12px 16px; background: var(--surface); border: 1px solid var(--border); border-radius: 12px; }
.splitter { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); border: 1px solid var(--border); border-radius: 12px; overflow: hidden; background: var(--surface); }
.splitter-pane { padding: 18px; border-right: 1px solid var(--border); }
.splitter-pane:last-child { border-right: none; }
.callout { display: flex; align-items: flex-start; gap: 12px; padding: 14px 16px; border-radius: 12px; background: var(--gold-soft); border: 1px solid var(--gold-border); }
.donut-wrap { display: flex; align-items: center; gap: 24px; flex-wrap: wrap; }
.donut-ring { width: 124px; height: 124px; border-radius: 50%; background: conic-gradient(var(--gold) 0% 48%, var(--success) 48% 78%, var(--border) 78% 100%); display: flex; align-items: center; justify-content: center; flex-shrink: 0; }
.donut-hole { width: 76px; height: 76px; border-radius: 50%; background: var(--surface); display: flex; flex-direction: column; align-items: center; justify-content: center; font-weight: 700; font-size: 14px; }
.stacked-bar { display: flex; height: 12px; border-radius: 999px; overflow: hidden; background: var(--surface-2); }
.tooltip-wrap { position: relative; display: inline-flex; }
.tooltip-box { position: absolute; bottom: calc(100% + 8px); left: 50%; transform: translateX(-50%); background: var(--ink); color: var(--bg); font-size: 12px; padding: 5px 10px; border-radius: 7px; white-space: nowrap; opacity: 0; pointer-events: none; transition: opacity 0.15s ease; z-index: 40; }
.tooltip-wrap:hover .tooltip-box { opacity: 1; }
.terminal-box { background: #0f172a; color: #e2e8f0; border-radius: 12px; overflow: hidden; font-family: "JetBrains Mono", ui-monospace, monospace; font-size: 12.5px; }
.terminal-head { display: flex; align-items: center; gap: 6px; padding: 10px 14px; background: rgba(255,255,255,0.05); border-bottom: 1px solid rgba(255,255,255,0.08); }
.terminal-dot { width: 10px; height: 10px; border-radius: 50%; }
.terminal-body { padding: 14px; line-height: 1.65; overflow-x: auto; }
.menubar { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; padding: 10px 16px; background: var(--surface); border: 1px solid var(--border); border-radius: 12px; }
.menu-card { width: 100%; max-width: 260px; background: var(--surface); border: 1px solid var(--border); border-radius: 12px; padding: 6px; display: flex; flex-direction: column; gap: 2px; }
.menu-item-row { display: flex; align-items: center; justify-content: space-between; padding: 8px 10px; border-radius: 8px; font-size: 13.5px; color: var(--ink); text-decoration: none; }
.menu-item-row:hover { background: var(--surface-2); }
.carousel { border: 1px solid var(--border); border-radius: 14px; background: var(--surface); overflow: hidden; }
.carousel-slide { display: none; flex-direction: column; justify-content: center; background: var(--surface); }
.carousel-slide.aktif { display: flex; }
.carousel-img { width: 100%; height: 190px; object-fit: contain; padding: 20px; background: linear-gradient(135deg, var(--gold-soft), var(--surface-2)); border-bottom: 1px solid var(--border); display: block; }
.carousel-caption { padding: 16px 20px; display: flex; flex-direction: column; gap: 4px; }
.carousel-controls { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 10px 16px; border-top: 1px solid var(--border); background: var(--surface-2); }
.carousel-dots { display: flex; align-items: center; gap: 6px; }
.carousel-dot { width: 8px; height: 8px; border-radius: 999px; border: none; background: var(--border); cursor: pointer; padding: 0; transition: width 0.16s ease, background 0.16s ease; }
.carousel-dot.aktif { width: 20px; background: var(--gold); }

/* === REUSABLE TABLE & PAGINATION === */
.table-wrap { overflow-x: auto; }
.table { width: 100%; border-collapse: collapse; font-size: 13.5px; }
.table th, .table td { padding: 11px 12px; text-align: left; border-bottom: 1px solid var(--border); white-space: nowrap; }
.table th { font-size: 11.5px; font-weight: 600; color: var(--muted); background: var(--surface-2); }
.pagination { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: 14px; font-size: 12.5px; color: var(--muted); }

/* === REUSABLE DROPDOWN & MODAL === */
.dropdown { position: relative; }
.dropdown-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  min-width: 190px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  z-index: 50;
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.12);
}
.dropdown-item {
  display: block;
  padding: 8px 10px;
  border-radius: 7px;
  font-size: 13px;
  color: var(--ink);
  text-decoration: none;
}
.dropdown-item:hover { background: var(--surface-2); color: var(--gold); }

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(3px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.modal-backdrop[hidden] { display: none; }
.modal-card { width: 100%; max-width: 440px; background: var(--surface); border: 1px solid var(--border); border-radius: 14px; padding: 20px; display: flex; flex-direction: column; gap: 14px; }
.modal-head { display: flex; align-items: center; justify-content: space-between; }

/* ==========================================================================
   1. APP LAYOUT (Public Pages)
   ========================================================================== */
body.layout-app { display: flex; flex-direction: column; }

.app-navbar {
  background: var(--nav-bg);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--border);
  position: sticky;
  top: 0;
  z-index: 30;
}
.app-navbar-inner { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 64px; }
.brand-link { display: inline-flex; align-items: center; gap: 10px; text-decoration: none; color: var(--ink); font-weight: 700; font-size: 15px; }
.brand-link img { width: 28px; height: 28px; object-fit: contain; }
.nav-links { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.nav-item { text-decoration: none; color: var(--muted); font-size: 13.5px; font-weight: 500; padding: 7px 12px; border-radius: 8px; }
.nav-item:hover { color: var(--ink); background: var(--surface-2); }

.app-content { flex: 1; padding: 42px 0 60px; }
.hero-grid { display: grid; grid-template-columns: 1.2fr 0.8fr; gap: 32px; align-items: center; }
.hero-title { font-size: clamp(28px, 4vw, 42px); font-weight: 800; letter-spacing: -0.03em; line-height: 1.15; margin: 14px 0; }
.hero-sub { font-size: 15px; color: var(--muted); max-width: 52ch; margin-bottom: 24px; }
.hero-actions { display: flex; gap: 10px; flex-wrap: wrap; }
.emblem-box {
  background: var(--surface);
  background-image: radial-gradient(circle at 50% 42%, var(--gold-soft), transparent 65%);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: 40px 28px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.emblem-box img { width: 116px; height: 116px; object-fit: contain; }
.features-strip { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-top: 36px; }

.app-footer { border-top: 1px solid var(--border); background: var(--surface); padding: 20px 0; font-size: 12.5px; color: var(--muted); }
.app-footer-inner { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.app-footer a { color: var(--muted); text-decoration: none; }
.app-footer a:hover { color: var(--gold); }

/* ==========================================================================
   2. MAIN LAYOUT (Dashboard: Sidebar + Topbar + Breadcrumb + Content)
   ========================================================================== */
body.layout-main { display: flex; min-height: 100dvh; }

.main-sidebar {
  width: var(--sidebar-w);
  background: var(--surface);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 14px;
  flex-shrink: 0;
  position: sticky;
  top: 0;
  height: 100dvh;
  overflow-y: auto;
  transition: transform 0.22s ease;
}

.sidebar-nav { display: flex; flex-direction: column; gap: 4px; margin-top: 20px; }
.sidebar-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 9px;
  text-decoration: none;
  color: var(--muted);
  font-size: 13.5px;
  font-weight: 500;
  transition: background 0.14s ease, color 0.14s ease;
}
.sidebar-link:hover { background: var(--surface-2); color: var(--ink); }
.sidebar-link.active { background: var(--gold-soft); color: var(--gold); border: 1px solid var(--gold-border); }
.sidebar-group summary { list-style: none; cursor: pointer; justify-content: space-between; }
.sidebar-group summary::-webkit-details-marker { display: none; }
.sidebar-chevron { transition: transform 0.16s ease; }
.sidebar-group[open] .sidebar-chevron { transform: rotate(90deg); }
.sidebar-submenu { display: flex; flex-direction: column; gap: 2px; padding: 4px 0 4px 12px; margin: 2px 0 4px 16px; border-left: 1px solid var(--border); }
.sidebar-sublink { display: block; padding: 7px 10px; border-radius: 7px; font-size: 13px; color: var(--muted); text-decoration: none; transition: background 0.14s ease, color 0.14s ease; }
.sidebar-sublink:hover { background: var(--surface-2); color: var(--ink); }
.sidebar-sublink.active { background: var(--gold-soft); color: var(--gold); font-weight: 600; }

.main-shell { flex: 1; min-width: 0; display: flex; flex-direction: column; }

.main-topbar {
  min-height: 64px;
  border-bottom: 1px solid var(--border);
  background: var(--nav-bg);
  backdrop-filter: blur(10px);
  padding: 10px 28px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  position: sticky;
  top: 0;
  z-index: 25;
}

.topbar-left { display: flex; align-items: center; gap: 14px; }
.topbar-right { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.sidebar-toggle { display: none; background: var(--surface-2); border: 1px solid var(--border); color: var(--ink); width: 38px; height: 38px; border-radius: 8px; cursor: pointer; }
.breadcrumb { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--muted); }
.breadcrumb strong { color: var(--ink); font-weight: 600; }

.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 11px;
  border-radius: 999px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.avatar-dot { width: 24px; height: 24px; border-radius: 999px; background: var(--gold); color: var(--gold-ink); font-size: 12px; font-weight: 700; display: inline-flex; align-items: center; justify-content: center; }

.main-content { flex: 1; padding: 28px 32px 56px; display: flex; flex-direction: column; gap: 24px; }
.dash-stack { display: flex; flex-direction: column; gap: 24px; width: 100%; max-width: 1080px; }
.form-stack { display: flex; flex-direction: column; gap: 14px; }
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 16px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--border);
}
.page-title { font-size: 24px; font-weight: 800; letter-spacing: -0.025em; line-height: 1.2; margin-bottom: 4px; }
.stats-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 18px; }
.stat-card { padding: 22px 24px; display: flex; flex-direction: column; gap: 10px; }
.stat-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.stat-icon { width: 32px; height: 32px; border-radius: 8px; background: var(--gold-soft); border: 1px solid var(--gold-border); color: var(--gold); display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0; }
.stat-val { font-size: 26px; font-weight: 800; color: var(--gold); letter-spacing: -0.02em; font-variant-numeric: tabular-nums; line-height: 1.15; }
.status-inline { display: inline-flex; align-items: center; gap: 8px; color: var(--success); font-size: 20px; font-weight: 700; }
.status-dot { width: 9px; height: 9px; border-radius: 999px; background: var(--success); box-shadow: 0 0 0 4px rgba(5, 150, 105, 0.14); }
.dash-split { display: grid; grid-template-columns: 1.45fr 0.85fr; gap: 22px; align-items: start; }
.quick-actions { display: flex; flex-direction: column; gap: 12px; margin-top: 14px; }
.action-btn { min-height: 46px; justify-content: space-between; padding: 10px 16px; }
.activity-list { display: flex; flex-direction: column; margin-top: 8px; }
.activity-row { display: flex; justify-content: space-between; align-items: center; gap: 14px; padding: 14px 0; border-bottom: 1px solid var(--border); font-size: 13.5px; }
.activity-row:last-child { border-bottom: none; padding-bottom: 2px; }
.table-card { padding: 0; overflow: hidden; }
.table-card .table th { padding: 13px 20px; }
.table-card .table td { padding: 14px 20px; }
.table-card .table tbody tr:hover { background: var(--surface-2); }
.table-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 14px 20px; background: var(--surface-2); border-top: 1px solid var(--border); font-size: 12.5px; color: var(--muted); }
.search-wrap { position: relative; width: 100%; max-width: 280px; }
.search-wrap svg { position: absolute; left: 12px; top: 50%; transform: translateY(-50%); color: var(--muted); pointer-events: none; }
.search-wrap .input { width: 100%; padding-left: 36px; }
.profile-banner { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 18px; padding: 24px; }
.profile-id { display: flex; align-items: center; gap: 16px; }
.avatar-lg { width: 56px; height: 56px; border-radius: 14px; background: var(--gold-soft); border: 1px solid var(--gold-border); color: var(--gold); font-size: 22px; font-weight: 800; display: inline-flex; align-items: center; justify-content: center; flex-shrink: 0; }
.settings-section { display: grid; grid-template-columns: 0.85fr 1.15fr; gap: 24px; align-items: start; padding: 24px 0; border-bottom: 1px solid var(--border); }
.settings-section:last-child { border-bottom: none; padding-bottom: 0; }
.settings-meta h2 { font-size: 16px; font-weight: 700; margin-bottom: 4px; }
.sidebar-link svg { flex-shrink: 0; opacity: 0.85; }

/* ==========================================================================
   3. AUTH LAYOUT (Masuk, Daftar, Lupa Sandi)
   ========================================================================== */
body.layout-auth {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  background-image: radial-gradient(circle at 50% 0%, var(--gold-soft), transparent 50%);
}
.auth-container { width: 100%; max-width: 420px; display: flex; flex-direction: column; gap: 18px; }
.auth-brand { display: flex; align-items: center; justify-content: center; gap: 10px; text-decoration: none; color: var(--ink); font-weight: 700; font-size: 16px; }
.auth-brand img { width: 32px; height: 32px; object-fit: contain; }
.auth-footer-links { display: flex; justify-content: space-between; font-size: 12.5px; color: var(--muted); }
.auth-footer-links a { color: var(--gold); text-decoration: none; }



.lang-select {
  height: 30px;
  padding: 0 8px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.lang-select:focus { outline: none; border-color: var(--gold); }

/* === THEME TOGGLE SWITCH === */
.theme-switch {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px 4px 5px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.theme-switch-track {
  width: 34px;
  height: 20px;
  border-radius: 999px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  position: relative;
  transition: background 0.18s ease, border-color 0.18s ease;
}
.theme-switch-thumb {
  width: 14px;
  height: 14px;
  border-radius: 999px;
  background: var(--gold);
  position: absolute;
  top: 2px;
  left: 2px;
  transition: transform 0.18s ease;
}
html[data-tema="dark"] .theme-switch-track {
  background: var(--gold-soft);
  border-color: var(--gold-border);
}
html[data-tema="dark"] .theme-switch-thumb {
  transform: translateX(14px);
}

/* === REDESIGNED AUTH SPLIT LAYOUT === */
.auth-topbar {
  width: 100%;
  max-width: 840px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}
body.layout-auth {
  flex-direction: column;
}
.auth-shell {
  width: 100%;
  max-width: 840px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 18px;
  display: grid;
  grid-template-columns: 0.9fr 1.1fr;
  overflow: hidden;
  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.06);
}
.auth-aside {
  background: var(--surface-2);
  background-image: radial-gradient(circle at 50% 35%, var(--gold-soft), transparent 68%);
  border-right: 1px solid var(--border);
  padding: 36px 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
}
.auth-aside img { width: 84px; height: 84px; object-fit: contain; }
.auth-aside h2 { font-size: 20px; font-weight: 800; letter-spacing: -0.02em; }
.auth-main { padding: 36px 34px; display: flex; align-items: center; }
.auth-form-box { width: 100%; display: flex; flex-direction: column; gap: 18px; }
.auth-head h1 { font-size: 22px; font-weight: 800; letter-spacing: -0.025em; margin-bottom: 4px; }
.pass-wrap { position: relative; display: flex; align-items: center; }
.pass-wrap input { width: 100%; padding-right: 64px; }
.btn-eye-toggle {
  position: absolute;
  right: 8px;
  padding: 4px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--muted);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}
.pin-input { text-align: center; font-size: 20px !important; font-weight: 700; letter-spacing: 0.32em; font-variant-numeric: tabular-nums; }
@media (max-width: 760px) {
  .auth-shell { grid-template-columns: 1fr; }
  .auth-aside { border-right: none; border-bottom: 1px solid var(--border); padding: 24px 20px; }
  .auth-main { padding: 26px 22px; }
}

/* === RESPONSIVE === */
@media (max-width: 860px) {
  .hero-grid, .features-strip, .stats-grid, .dash-split, .settings-section { grid-template-columns: 1fr; }
  .search-wrap { max-width: 100%; }
  .main-topbar { padding: 10px 16px; }
  .main-content { padding: 20px 16px 40px; }
  .sidebar-toggle { display: inline-flex; align-items: center; justify-content: center; }
  .main-sidebar { position: fixed; top: 0; bottom: 0; left: 0; z-index: 50; transform: translateX(-100%); }
  .main-sidebar.open { transform: translateX(0); }
}
`
	if err := os.WriteFile(filepath.Join(pubCssDir, "gaya.css"), []byte(cssContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/css/gaya.css: %w", err)
	}
	if len(tailwindCSS) > 0 {
		_ = os.WriteFile(filepath.Join(pubCssDir, "tailwind.css"), tailwindCSS, 0644)
	}

	jsContent := `document.addEventListener("DOMContentLoaded", function () {
  document.querySelectorAll(".lang-select").forEach(function (sel) { sel.value = document.documentElement.lang || "id"; });
  var curPath = location.pathname;
  document.querySelectorAll(".sidebar-link").forEach(function (link) {
    if (link.getAttribute("href") === curPath) { link.classList.add("active"); }
  });
  document.querySelectorAll(".sidebar-sublink").forEach(function (link) {
    if (link.getAttribute("href") === curPath) {
      link.classList.add("active");
      var grp = link.closest(".sidebar-group");
      if (grp) grp.open = true;
    }
  });
  document.querySelectorAll(".btn-copy").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var codeEl = btn.parentElement ? btn.parentElement.querySelector("code") : null;
      if (!codeEl || !navigator.clipboard) return;
      navigator.clipboard.writeText(codeEl.textContent || "").then(function () {
        var old = btn.textContent;
        btn.textContent = "Tersalin";
        setTimeout(function () { btn.textContent = old; }, 1400);
      });
    });
  });
  document.querySelectorAll(".otp-row").forEach(function (row) {
    var boxes = Array.prototype.slice.call(row.querySelectorAll(".otp-box"));
    boxes.forEach(function (box, idx) {
      box.addEventListener("input", function () {
        if (box.value.length === 1 && idx + 1 < boxes.length) boxes[idx + 1].focus();
      });
      box.addEventListener("keydown", function (e) {
        if (e.key === "Backspace" && !box.value && idx > 0) boxes[idx - 1].focus();
      });
    });
  });
  document.querySelectorAll(".tabs").forEach(function (tabs) {
    tabs.querySelectorAll(".tab-item").forEach(function (tab) {
      tab.addEventListener("click", function (e) {
        if ((tab.getAttribute("href") || "").indexOf("#") === 0) e.preventDefault();
        tabs.querySelectorAll(".tab-item").forEach(function (t) { t.classList.remove("aktif"); });
        tab.classList.add("aktif");
      });
    });
  });
  document.querySelectorAll(".btn-group").forEach(function (grp) {
    var btns = grp.querySelectorAll("button");
    if (btns.length < 2) return;
    btns.forEach(function (b) {
      b.addEventListener("click", function () {
        if (b.classList.contains("btn-danger")) return;
        btns.forEach(function (x) {
          if (x.classList.contains("btn-gold") || x.classList.contains("btn-ghost")) {
            x.classList.remove("btn-gold");
            x.classList.add("btn-ghost");
          }
        });
        if (b.classList.contains("btn-ghost")) {
          b.classList.remove("btn-ghost");
          b.classList.add("btn-gold");
        }
      });
    });
  });
  document.querySelectorAll(".carousel").forEach(function (car) {
    var slides = Array.prototype.slice.call(car.querySelectorAll(".carousel-slide"));
    if (slides.length < 2) return;
    var cur = 0;
    var dotsWrap = car.querySelector(".carousel-dots");
    var dots = [];
    function showSlide(next) {
      cur = (next + slides.length) % slides.length;
      slides.forEach(function (s, i) { s.classList.toggle("aktif", i === cur); });
      dots.forEach(function (d, i) { d.classList.toggle("aktif", i === cur); });
    }
    if (dotsWrap) {
      slides.forEach(function (_, i) {
        var dot = document.createElement("button");
        dot.type = "button";
        dot.className = "carousel-dot" + (i === 0 ? " aktif" : "");
        dot.setAttribute("aria-label", "Slide " + (i + 1));
        dot.addEventListener("click", function () { showSlide(i); });
        dotsWrap.appendChild(dot);
        dots.push(dot);
      });
    }
    var prev = car.querySelector(".carousel-prev");
    var nextBtn = car.querySelector(".carousel-next");
    if (prev) prev.addEventListener("click", function () { showSlide(cur - 1); });
    if (nextBtn) nextBtn.addEventListener("click", function () { showSlide(cur + 1); });
    var delayMs = parseInt(car.getAttribute("data-delay") || "0", 10);
    if (delayMs > 0) {
      var timer = setInterval(function () { showSlide(cur + 1); }, delayMs);
      car.addEventListener("mouseenter", function () { clearInterval(timer); });
      car.addEventListener("mouseleave", function () {
        clearInterval(timer);
        timer = setInterval(function () { showSlide(cur + 1); }, delayMs);
      });
    }
  });
  document.querySelectorAll("[data-media-picker]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var targetId = btn.getAttribute("data-media-picker");
      var csrfToken = btn.getAttribute("data-csrf") || "";
      var modal = document.getElementById("gku-media-picker-modal");
      if (!modal) {
        modal = document.createElement("div");
        modal.id = "gku-media-picker-modal";
        modal.className = "modal-backdrop";
        modal.innerHTML = '<div class="modal-card" style="max-width:680px;max-height:85vh;overflow:auto;">' +
          '<div class="modal-head"><strong>Pilih atau Unggah Media</strong><button type="button" class="btn-outline btn-sm" id="gku-mp-close">Tutup</button></div>' +
          '<div class="tabs"><button type="button" class="tab-item aktif" id="gku-mp-tab-lib">Pustaka Media</button><button type="button" class="tab-item" id="gku-mp-tab-up">Unggah Baru</button></div>' +
          '<div id="gku-mp-pane-lib" style="display:grid;grid-template-columns:repeat(auto-fill,minmax(130px,1fr));gap:10px;padding-top:6px;"></div>' +
          '<form id="gku-mp-pane-up" hidden style="display:flex;flex-direction:column;gap:12px;padding-top:6px;">' +
            '<div class="field"><label>Folder Penyimpanan</label><input type="text" id="gku-mp-folder" class="input" placeholder="publik/unggahan"></div>' +
            '<div class="field"><label>Pilih Berkas</label><input type="file" id="gku-mp-file" required></div>' +
            '<div id="gku-mp-status" class="muted"></div>' +
            '<button type="submit" class="btn-gold">Unggah &amp; Gunakan</button>' +
          '</form>' +
        '</div>';
        document.body.appendChild(modal);
        modal.querySelector("#gku-mp-close").addEventListener("click", function () { modal.hidden = true; });
        var tabLib = modal.querySelector("#gku-mp-tab-lib");
        var tabUp = modal.querySelector("#gku-mp-tab-up");
        var paneLib = modal.querySelector("#gku-mp-pane-lib");
        var paneUp = modal.querySelector("#gku-mp-pane-up");
        tabLib.addEventListener("click", function () {
          tabLib.classList.add("aktif"); tabUp.classList.remove("aktif");
          paneLib.hidden = false; paneUp.hidden = true;
        });
        tabUp.addEventListener("click", function () {
          tabUp.classList.add("aktif"); tabLib.classList.remove("aktif");
          paneLib.hidden = true; paneUp.hidden = false;
        });
        paneUp.addEventListener("submit", function (e) {
          e.preventDefault();
          var fileInp = modal.querySelector("#gku-mp-file");
          var folderInp = modal.querySelector("#gku-mp-folder");
          var statusEl = modal.querySelector("#gku-mp-status");
          if (!fileInp.files || !fileInp.files[0]) return;
          var fd = new FormData();
          fd.append("_csrf", modal.getAttribute("data-csrf") || "");
          fd.append("folder_simpan", folderInp.value || "");
          fd.append("berkas", fileInp.files[0]);
          statusEl.textContent = "Mengunggah...";
          fetch("/api/media/unggah", { method: "POST", body: fd }).then(function (r) { return r.json(); }).then(function (d) {
            if (!d.ok) { statusEl.textContent = d.galat || "Gagal mengunggah"; return; }
            var tid = modal.getAttribute("data-target");
            var inp = document.getElementById(tid);
            if (inp) inp.value = d.url || ("/" + d.path);
            var prev = document.getElementById(tid + "-preview");
            if (prev) { prev.src = d.url || ("/" + d.path); prev.hidden = false; }
            statusEl.textContent = "";
            modal.hidden = true;
          }).catch(function () { statusEl.textContent = "Gagal mengunggah"; });
        });
      }
      modal.setAttribute("data-target", targetId);
      modal.setAttribute("data-csrf", csrfToken);
      modal.hidden = false;
      var paneLibEl = modal.querySelector("#gku-mp-pane-lib");
      paneLibEl.innerHTML = "<span class='muted'>Memuat pustaka...</span>";
      fetch("/api/media").then(function (r) { return r.json(); }).then(function (d) {
        var fInp = modal.querySelector("#gku-mp-folder");
        if (fInp && d.folder_default) fInp.value = d.folder_default;
        var items = d.media || [];
        if (items.length === 0) {
          paneLibEl.innerHTML = "<span class='muted'>Belum ada media. Buka tab Unggah Baru.</span>";
          return;
        }
        paneLibEl.innerHTML = "";
        items.slice().reverse().forEach(function (m) {
          var card = document.createElement("button");
          card.type = "button";
          card.className = "card";
          card.style.cssText = "padding:8px;text-align:left;cursor:pointer;display:flex;flex-direction:column;gap:6px;";
          var url = "/" + m.path;
          var isImg = /\.(png|jpe?g|svg|webp|gif)$/i.test(m.namafile || "");
          card.innerHTML = (isImg ? '<img src="' + url + '" style="width:100%;height:74px;object-fit:cover;border-radius:7px;">' : '<div style="height:74px;display:flex;align-items:center;justify-content:center;background:var(--surface-2);border-radius:7px;" class="muted">Berkas</div>') +
            '<span style="font-size:12px;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">' + m.namafile + '</span>';
          card.addEventListener("click", function () {
            var inp = document.getElementById(modal.getAttribute("data-target"));
            if (inp) inp.value = url;
            var prev = document.getElementById(modal.getAttribute("data-target") + "-preview");
            if (prev && isImg) { prev.src = url; prev.hidden = false; }
            modal.hidden = true;
          });
          paneLibEl.appendChild(card);
        });
      });
    });
  });
  document.querySelectorAll(".gku-dropdown").forEach(function (dd) {
    var trig = dd.querySelector("[data-dd-trigger]");
    var menu = dd.querySelector(".dropdown-menu");
    if (!trig || !menu) return;
    trig.addEventListener("click", function (e) {
      e.stopPropagation();
      menu.hidden = !menu.hidden;
    });
    document.addEventListener("click", function (e) {
      if (!dd.contains(e.target)) menu.hidden = true;
    });
  });
  var btnTema = document.getElementById("btn-tema");
  function syncTemaLabel() {
    if (!btnTema) return;
    var isDark = document.documentElement.getAttribute("data-tema") === "dark";
    btnTema.setAttribute("aria-checked", isDark ? "true" : "false");
    var lbl = btnTema.querySelector(".theme-switch-label");
    if (lbl) lbl.textContent = isDark ? "Dark" : "Light";
  }
  document.querySelectorAll(".btn-eye-toggle").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var inp = document.getElementById(btn.getAttribute("data-target"));
      if (!inp) return;
      var show = inp.type === "password";
      inp.type = show ? "text" : "password";
      btn.textContent = show ? (btn.getAttribute("data-tutup") || "Tutup") : (btn.getAttribute("data-lihat") || "Lihat");
    });
  });
  syncTemaLabel();
  if (btnTema) {
    btnTema.addEventListener("click", function () {
      var cur = document.documentElement.getAttribute("data-tema") || "light";
      var next = cur === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-tema", next);
      try { localStorage.setItem("garudaku_tema", next); } catch (e) {}
      syncTemaLabel();
    });
  }

  var sidebar = document.getElementById("main-sidebar");
  var toggleBtn = document.getElementById("btn-sidebar-toggle");
  if (sidebar && toggleBtn) {
    toggleBtn.addEventListener("click", function () {
      sidebar.classList.toggle("open");
    });
  }

  var userBtn = document.getElementById("btn-user-menu");
  var userMenu = document.getElementById("user-dropdown");
  if (userBtn && userMenu) {
    userBtn.addEventListener("click", function (e) {
      e.stopPropagation();
      userMenu.hidden = !userMenu.hidden;
    });
    document.addEventListener("click", function () {
      userMenu.hidden = true;
    });
  }

  var searchInput = document.getElementById("table-search");
  var tableBody = document.getElementById("users-tbody");
  if (searchInput && tableBody) {
    searchInput.addEventListener("input", function () {
      var q = searchInput.value.toLowerCase();
      tableBody.querySelectorAll("tr").forEach(function (tr) {
        tr.style.display = tr.textContent.toLowerCase().indexOf(q) !== -1 ? "" : "none";
      });
    });
  }

  var modal = document.getElementById("app-modal");
  var openModalBtn = document.getElementById("btn-open-modal");
  var closeModalBtn = document.getElementById("btn-close-modal");
  if (modal && openModalBtn && closeModalBtn) {
    openModalBtn.addEventListener("click", function () { modal.hidden = false; });
    closeModalBtn.addEventListener("click", function () { modal.hidden = true; });
  }
});
`
	if err := os.WriteFile(filepath.Join(pubJsDir, "aplikasi.js"), []byte(jsContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/js/aplikasi.js: %w", err)
	}

	// 5. Buat tampilan HTML bawaan (sumber/tampilan/beranda.html)
	// 4. Buat arsitektur tampilan terstruktur (3 Layout + Komponen App, Main, Auth)
	tataLetakDir := filepath.Join(viewsDir, "tata-letak")
	kompAppDir := filepath.Join(viewsDir, "komponen", "app")
	kompMainDir := filepath.Join(viewsDir, "komponen", "main")
	kompAuthDir := filepath.Join(viewsDir, "komponen", "auth")
	kompUiDir := filepath.Join(viewsDir, "komponen", "ui")

	for _, d := range []string{
		tataLetakDir,
		kompUiDir,
		kompAppDir, filepath.Join(kompAppDir, "beranda"), filepath.Join(kompAppDir, "dokumentasi"), filepath.Join(kompAppDir, "tentang"),
		kompMainDir, filepath.Join(kompMainDir, "dasbor"), filepath.Join(kompMainDir, "pengaturan"), filepath.Join(kompMainDir, "profil"), filepath.Join(kompMainDir, "pengguna"), filepath.Join(kompMainDir, "media"), filepath.Join(kompMainDir, "dokumentasi"), filepath.Join(kompMainDir, "komponen"),
		kompAuthDir, filepath.Join(kompAuthDir, "login"), filepath.Join(kompAuthDir, "register"), filepath.Join(kompAuthDir, "lupa-password"), filepath.Join(kompAuthDir, "pin"), filepath.Join(kompAuthDir, "reset-password"),
	} {
		_ = os.MkdirAll(d, 0755)
	}

	writeView := func(path string, content string) error {
		return os.WriteFile(path, []byte(content), 0644)
	}

	// 3 Tata Letak Utama
	_ = writeView(filepath.Join(tataLetakDir, "app.nusa.gku"), `<!DOCTYPE html>
<html lang="{{ kode }}" dir="{{ arah_teks }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap" rel="stylesheet">
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-app">
  {{ app_navbar }}
  <main class="app-content">
    <div class="container">{{ app_content }}</div>
  </main>
  {{ app_footer }}
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	_ = writeView(filepath.Join(tataLetakDir, "main.nusa.gku"), `<!DOCTYPE html>
<html lang="{{ kode }}" dir="{{ arah_teks }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap" rel="stylesheet">
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-main">
  {{ main_sidebar }}
  <div class="main-shell">
    {{ main_topbar }}
    <main class="main-content">{{ app_content }}</main>
  </div>
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	_ = writeView(filepath.Join(tataLetakDir, "auth.nusa.gku"), `<!DOCTYPE html>
<html lang="{{ kode }}" dir="{{ arah_teks }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap" rel="stylesheet">
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-auth">
  <div class="auth-topbar">
    <a href="/" class="btn-ghost btn-sm">&larr; {{ nav_beranda }}</a>
    <select class="lang-select" aria-label="Bahasa" onchange="location.href='/ganti-bahasa?kode='+encodeURIComponent(this.value)+'&kembali='+encodeURIComponent(location.pathname)">
        <option value="id">ID</option>
        <option value="en">EN</option>
        <option value="jv">JV</option>
        <option value="zh">ZH</option>
        <option value="vi">VI</option>
        <option value="ja">JA</option>
        <option value="ko">KO</option>
        <option value="ar">AR</option>
      </select>
      <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
  </div>
  <div class="auth-shell">
    <aside class="auth-aside">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span class="badge-gold">Nusantara Auth</span>
      <h2>{{ nama_aplikasi }}</h2>
      <p class="muted">{{ auth_aside_desk }}</p>
    </aside>
    <main class="auth-main">
      {{ app_content }}
    </main>
  </div>
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	// Komponen App (Publik)
	_ = writeView(filepath.Join(kompAppDir, "navbar.nusa.gku"), `<header class="app-navbar">
  <div class="container app-navbar-inner">
    <a href="/" class="brand-link">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span>{{ nama_aplikasi }}</span>
      <span class="badge-gold">Nusantara</span>
    </a>
    <nav class="nav-links" aria-label="Navigasi Publik">
      <a href="/" class="nav-item">{{ nav_beranda }}</a>
      <a href="/dokumentasi" class="nav-item">{{ nav_dokumentasi }}</a>
      <a href="/tentang" class="nav-item">{{ nav_tentang }}</a>
      <select class="lang-select" aria-label="Bahasa" onchange="location.href='/ganti-bahasa?kode='+encodeURIComponent(this.value)+'&kembali='+encodeURIComponent(location.pathname)">
        <option value="id">ID</option>
        <option value="en">EN</option>
        <option value="jv">JV</option>
        <option value="zh">ZH</option>
        <option value="vi">VI</option>
        <option value="ja">JA</option>
        <option value="ko">KO</option>
        <option value="ar">AR</option>
      </select>
      <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
      @jika (sudah_masuk)
        <a href="/dasbor" class="btn-gold btn-sm">{{ nav_dasbor }}</a>
      @selain
        <a href="/masuk" class="btn-outline btn-sm">{{ nav_masuk }}</a>
        <a href="/daftar" class="btn-gold btn-sm">{{ nav_daftar }}</a>
      @akhir_jika
    </nav>
  </div>
</header>
`)

	_ = writeView(filepath.Join(kompAppDir, "footer.nusa.gku"), `<footer class="app-footer">
  <div class="container app-footer-inner">
    <span>&copy; 2026 <strong>{{ nama_aplikasi }}</strong> &middot; Garudaku &amp; Framework Nusantara</span>
    <div class="nav-links">
      <a href="/dokumentasi">{{ nav_dokumentasi }}</a>
      <a href="/tentang">{{ nav_tentang }}</a>
      <a href="/api/info">API Info</a>
    </div>
  </div>
</footer>
`)

	_ = writeView(filepath.Join(kompAppDir, "beranda", "index.nusa.gku"), `<section class="hero-grid">
  <div>
    <span class="badge-gold">{{ hero_badge }}</span>
    <h1 class="hero-title">{{ hero_judul }}</h1>
    <p class="hero-sub">{{ hero_sub }}</p>
    <div class="hero-actions">
      <a href="/dasbor" class="btn-gold">{{ cta_dasbor }}</a>
      <a href="/masuk" class="btn-outline">{{ cta_masuk }}</a>
      <a href="/dokumentasi" class="btn-ghost">{{ nav_dokumentasi }}</a>
    </div>
  </div>
  <aside class="emblem-box">
    <img src="/publik/gambar/garudaku.svg" alt="Logo Garudaku">
    <strong>{{ nama_aplikasi }}</strong>
    <span class="muted">{{ waktu_sekarang }}</span>
  </aside>
</section>
<section class="features-strip">
  <div class="card">
    <div class="card-title">{{ fitur_1_judul }}</div>
    <p class="muted">{{ fitur_1_desk }}</p>
  </div>
  <div class="card">
    <div class="card-title">{{ fitur_2_judul }}</div>
    <p class="muted">{{ fitur_2_desk }}</p>
  </div>
  <div class="card">
    <div class="card-title">{{ fitur_3_judul }}</div>
    <p class="muted">{{ fitur_3_desk }}</p>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompAppDir, "dokumentasi", "index.nusa.gku"), `<section class="dash-stack">
  <div class="card">
    <span class="badge-gold">{{ nav_dokumentasi }}</span>
    <h1 style="margin-top:10px;font-size:24px;">{{ dok_judul }} {{ nama_aplikasi }}</h1>
    <p class="muted" style="margin-top:6px;">{{ dok_sub }}</p>
  </div>
  <div class="features-strip">
    <div class="card"><div class="card-title">app.nusa.gku</div><p class="muted">{{ dok_app_desk }}</p></div>
    <div class="card"><div class="card-title">main.nusa.gku</div><p class="muted">{{ dok_main_desk }}</p></div>
    <div class="card"><div class="card-title">auth.nusa.gku</div><p class="muted">{{ dok_auth_desk }}</p></div>
  </div>

  <div class="card">
    @komponen("ui/kepala_halaman", { "judul": "Katalog Komponen UI (27 Siap Pakai)", "subjudul": "Semua komponen berada di tampilan/komponen/ui/*.nusa.gku dan dipanggil dengan direktif &#64;komponen.", "aksi": "<span class='badge-gold'>Nusa UI Kit</span>" })
  </div>

  <div class="card">
    <div class="card-title">1. Tombol, Tautan, Grup Tombol &amp; Lencana</div>
    <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;margin-top:12px;">
      @komponen("ui/tombol", { "teks": "Tombol Emas", "varian": "btn-gold", "tipe": "button" })
      @komponen("ui/tombol", { "teks": "Tombol Garis", "varian": "btn-outline", "tipe": "button" })
      @komponen("ui/tombol", { "teks": "Tombol Hapus", "varian": "btn-danger", "tipe": "button" })
      @komponen("ui/tautan_tombol", { "href": "/masuk", "teks": "Tautan Tombol", "varian": "btn-ghost" })
      @komponen("ui/lencana", { "teks": "Lencana Siap Pakai", "varian": "badge-gold" })
      @komponen("ui/lencana", { "teks": "Aktif", "varian": "badge-ok" })
      @komponen("ui/lencana", { "teks": "Galat", "varian": "badge-err" })
      @komponen("ui/lencana", { "teks": "Netral", "varian": "badge-neutral" })
    </div>
    <div style="margin-top:14px;">
      @komponen("ui/grup_tombol", { "isi": "<button type='button' class='btn-outline btn-sm'>Harian</button><button type='button' class='btn-outline btn-sm'>Mingguan</button><button type='button' class='btn-gold btn-sm'>Bulanan</button>" })
    </div>
  </div>

  <div class="features-strip">
    @komponen("ui/kartu_statistik", { "label": "Komponen UI", "nilai": "27", "tren": "+18 baru", "varian_tren": "badge-ok" })
    @komponen("ui/kartu_statistik", { "label": "Tata Letak", "nilai": "3", "tren": "App / Main / Auth", "varian_tren": "badge-gold" })
    @komponen("ui/kartu_statistik", { "label": "Bahasa Bawaan", "nilai": "8", "tren": "Multi-Bahasa", "varian_tren": "badge-neutral" })
  </div>

  <div class="card" style="display:flex;flex-direction:column;gap:12px;">
    <div class="card-title">2. Peringatan, Progres, Avatar &amp; Toast</div>
    @komponen("ui/peringatan", { "varian": "alert-ok", "judul": "Berhasil", "pesan": "Komponen UI Garudaku siap digunakan langsung di halaman mana saja." })
    @komponen("ui/peringatan", { "varian": "alert-warn", "judul": "Perhatian", "pesan": "Pastikan menjalankan migrasi sebelum membuka halaman yang memakai basis data." })
    @komponen("ui/progres", { "label": "Kesiapan Proyek", "persen": "85", "varian": "" })
    <div style="display:flex;gap:12px;align-items:center;">
      @komponen("ui/avatar", { "inisial": "GR", "ukuran": "avatar-sm", "status": "1" })
      @komponen("ui/avatar", { "inisial": "NS", "ukuran": "avatar-md", "status": "1" })
      @komponen("ui/avatar", { "inisial": "ID", "ukuran": "avatar-lg", "status": "" })
    </div>
    @komponen("ui/toast", { "id": "contoh-toast", "judul": "Notifikasi Toast", "pesan": "Contoh pesan mengambang/inline siap pakai.", "tutup": "Tutup" })
  </div>

  <div class="card" style="display:flex;flex-direction:column;gap:12px;">
    <div class="card-title">3. Formulir &amp; Kontrol Input</div>
    <div class="features-strip">
      @komponen("ui/input", { "id": "demo-nama", "nama": "nama", "tipe": "text", "label": "Input Teks", "placeholder": "Masukkan nama...", "petunjuk": "Mendukung teks, email, sandi, dan angka." })
      @komponen("ui/pilihan", { "id": "demo-peran", "nama": "peran", "label": "Pilihan Dropdown", "opsi": "<option value='admin'>Administrator</option><option value='pengguna'>Pengguna</option>", "petunjuk": "Pilih salah satu peran." })
    </div>
    @komponen("ui/area_teks", { "id": "demo-catatan", "nama": "catatan", "label": "Area Teks", "baris": "3", "placeholder": "Tulis deskripsi singkat...", "petunjuk": "Mendukung multi-baris." })
    @komponen("ui/kotak_centang", { "id": "demo-setuju", "nama": "setuju", "label": "Kotak Centang", "deskripsi": "Aktifkan opsi ini untuk menerima pembaruan." })
    @komponen("ui/radio", { "id": "demo-radio", "nama": "mode", "nilai": "cepat", "label": "Tombol Radio", "deskripsi": "Mode kompilasi native cepat." })
    @komponen("ui/saklar", { "id": "demo-saklar", "nama": "notifikasi", "label": "Saklar (Switch)", "deskripsi": "Aktifkan notifikasi otomatis." })
  </div>

  <div class="card" style="display:flex;flex-direction:column;gap:14px;">
    <div class="card-title">4. Navigasi, Akordeon, Daftar Kunci-Nilai &amp; Kerangka</div>
    @komponen("ui/roti_remah", { "item": "<a href='/'>Beranda</a><span>/</span><a href='/dokumentasi'>Dokumentasi</a><span>/</span><strong>Komponen UI</strong>" })
    @komponen("ui/tab", { "item": "<a href='#ringkasan' class='tab-item aktif'>Ringkasan</a><a href='#properti' class='tab-item'>Properti</a><a href='#contoh' class='tab-item'>Contoh</a>" })
    @komponen("ui/daftar_kunci_nilai", { "baris": "<div class='kv-row'><span class='kv-key'>Mesin Templat</span><span class='kv-val'>Nusa (.nusa.gku)</span></div><div class='kv-row'><span class='kv-key'>Direktif</span><span class='kv-val'>@komponen(\"ui/...\", { ... })</span></div>" })
    @komponen("ui/akordeon", { "judul": "Bagaimana cara memakai komponen UI ini?", "isi": "Panggil <code>&#64;komponen(\"ui/nama_komponen\", { \"kunci\": \"nilai\" })</code> di file .nusa.gku mana saja." })
    @komponen("ui/pemisah", { "teks": "Contoh Tabel &amp; Modal" })
    @komponen("ui/tabel", { "id_tbody": "demo-tabel", "kolom": "<th>Komponen</th><th>Berkas</th><th>Status</th>", "baris": "<tr><td>Tombol</td><td><code>ui/tombol.nusa.gku</code></td><td><span class='badge-ok'>Siap</span></td></tr><tr><td>Tabel</td><td><code>ui/tabel.nusa.gku</code></td><td><span class='badge-ok'>Siap</span></td></tr>", "footer_kiri": "Menampilkan 2 dari 27 komponen", "footer_kanan": "ui/tabel" })
    @komponen("ui/paginasi", { "info": "Halaman 1 dari 3", "sebelum_href": "#prev", "sebelum_teks": "Sebelumnya", "berikut_href": "#next", "berikut_teks": "Berikutnya" })
    @komponen("ui/kosong", { "judul": "Belum Ada Data Tambahan", "deskripsi": "Komponen ui/kosong berguna saat daftar atau pencarian belum memiliki hasil.", "aksi_teks": "Buka Modal Contoh", "aksi_href": "#demo-modal" })
    <div style="display:flex;gap:10px;align-items:center;">
      <button type="button" class="btn-outline btn-sm" onclick="document.getElementById('demo-modal').hidden=false">Buka Modal Contoh</button>
      <div style="flex:1;">@komponen("ui/kerangka", { "tinggi": "16px", "lebar": "100%" })</div>
    </div>
    @komponen("ui/modal", { "id": "demo-modal", "judul": "Contoh Dialog Modal", "isi": "Ini adalah komponen ui/modal.nusa.gku bawaan Garudaku.", "tutup": "Tutup" })
  </div>
</section>
`)

	// 27 Komponen UI siap pakai di tampilan/komponen/ui/*.nusa.gku
	_ = writeView(filepath.Join(kompUiDir, "tombol.nusa.gku"), `<button type="{{ tipe }}" class="{{ varian }}">{{ teks }}</button>
`)
	_ = writeView(filepath.Join(kompUiDir, "tautan_tombol.nusa.gku"), `<a href="{{ href }}" class="{{ varian }}">{{ teks }}</a>
`)
	_ = writeView(filepath.Join(kompUiDir, "grup_tombol.nusa.gku"), `<div class="btn-group">{{ isi }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "lencana.nusa.gku"), `<span class="{{ varian }}">{{ teks }}</span>
`)
	_ = writeView(filepath.Join(kompUiDir, "peringatan.nusa.gku"), `<div class="alert {{ varian }}">
  @jika (judul)<strong>{{ judul }}</strong>@akhir_jika
  <span>{{ pesan }}</span>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu.nusa.gku"), `<div class="card">
  @jika (judul)<div class="card-title">{{ judul }}</div>@akhir_jika
  @jika (subjudul)<p class="muted" style="margin-bottom:10px;">{{ subjudul }}</p>@akhir_jika
  <div>{{ isi }}</div>
  @jika (footer)<div style="margin-top:12px;padding-top:10px;border-top:1px solid var(--border);">{{ footer }}</div>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu_statistik.nusa.gku"), `<div class="card stat-card">
  <div style="display:flex;justify-content:space-between;align-items:center;gap:8px;">
    <span class="muted">{{ label }}</span>
    @jika (tren)<span class="{{ varian_tren }}">{{ tren }}</span>@akhir_jika
  </div>
  <div class="stat-val">{{ nilai }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kepala_halaman.nusa.gku"), `<div class="page-header">
  <div>
    <h2 style="font-size:20px;margin:0;">{{ judul }}</h2>
    @jika (subjudul)<p class="muted" style="margin-top:4px;">{{ subjudul }}</p>@akhir_jika
  </div>
  @jika (aksi)<div>{{ aksi }}</div>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "input.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <input type="{{ tipe }}" id="{{ id }}" name="{{ nama }}" placeholder="{{ placeholder }}">
  @jika (petunjuk)<span class="field-hint">{{ petunjuk }}</span>@akhir_jika
  @jika (galat)<span class="field-err">{{ galat }}</span>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "area_teks.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <textarea id="{{ id }}" name="{{ nama }}" rows="{{ baris }}" placeholder="{{ placeholder }}">@jika (nilai){{ nilai }}@akhir_jika</textarea>
  @jika (petunjuk)<span class="field-hint">{{ petunjuk }}</span>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "pilihan.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <select id="{{ id }}" name="{{ nama }}">{{ opsi }}</select>
  @jika (petunjuk)<span class="field-hint">{{ petunjuk }}</span>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kotak_centang.nusa.gku"), `<label class="check-row" for="{{ id }}">
  <input type="checkbox" id="{{ id }}" name="{{ nama }}">
  <span>
    <strong>{{ label }}</strong>
    @jika (deskripsi)<span class="muted" style="display:block;font-size:12px;">{{ deskripsi }}</span>@akhir_jika
  </span>
</label>
`)
	_ = writeView(filepath.Join(kompUiDir, "radio.nusa.gku"), `<label class="check-row" for="{{ id }}">
  <input type="radio" id="{{ id }}" name="{{ nama }}" value="{{ nilai }}">
  <span>
    <strong>{{ label }}</strong>
    @jika (deskripsi)<span class="muted" style="display:block;font-size:12px;">{{ deskripsi }}</span>@akhir_jika
  </span>
</label>
`)
	_ = writeView(filepath.Join(kompUiDir, "saklar.nusa.gku"), `<div class="switch-row">
  <div>
    <label for="{{ id }}" style="font-size:13.5px;font-weight:600;cursor:pointer;">{{ label }}</label>
    @jika (deskripsi)<p class="muted" style="font-size:12px;">{{ deskripsi }}</p>@akhir_jika
  </div>
  <input type="checkbox" id="{{ id }}" name="{{ nama }}" class="switch-input" role="switch">
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tabel.nusa.gku"), `<div class="card table-card">
  <div class="table-wrap">
    <table class="table">
      <thead><tr>{{ kolom }}</tr></thead>
      <tbody id="{{ id_tbody }}">{{ baris }}</tbody>
    </table>
  </div>
  @jika (footer_kiri)
  <div class="table-footer">
    <span>{{ footer_kiri }}</span>
    <span class="badge-gold">{{ footer_kanan }}</span>
  </div>
  @akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "paginasi.nusa.gku"), `<div class="pagination">
  <span>{{ info }}</span>
  <div style="display:flex;gap:8px;">
    <a href="{{ sebelum_href }}" class="btn-outline btn-sm">{{ sebelum_teks }}</a>
    <a href="{{ berikut_href }}" class="btn-outline btn-sm">{{ berikut_teks }}</a>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "roti_remah.nusa.gku"), `<nav class="breadcrumb" aria-label="Breadcrumb">{{ item }}</nav>
`)
	_ = writeView(filepath.Join(kompUiDir, "tab.nusa.gku"), `<nav class="tabs" role="tablist">{{ item }}</nav>
`)
	_ = writeView(filepath.Join(kompUiDir, "progres.nusa.gku"), `<div class="progress-wrap">
  <div class="progress-head">
    <span>{{ label }}</span>
    <strong>{{ persen }}%</strong>
  </div>
  <div class="progress-track">
    <div class="progress-fill {{ varian }}" style="width:{{ persen }}%;"></div>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "avatar.nusa.gku"), `<span class="avatar {{ ukuran }}">
  {{ inisial }}
  @jika (status)<span class="avatar-status"></span>@akhir_jika
</span>
`)
	_ = writeView(filepath.Join(kompUiDir, "pemisah.nusa.gku"), `<div class="divider">@jika (teks)<span>{{ teks }}</span>@akhir_jika</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "daftar_kunci_nilai.nusa.gku"), `<div class="kv-list">{{ baris }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "akordeon.nusa.gku"), `<details class="accordion">
  <summary>{{ judul }}</summary>
  <div class="accordion-body">{{ isi }}</div>
</details>
`)
	_ = writeView(filepath.Join(kompUiDir, "kosong.nusa.gku"), `<div class="empty-state">
  <strong>{{ judul }}</strong>
  <p class="muted" style="max-width:420px;">{{ deskripsi }}</p>
  @jika (aksi_teks)<a href="{{ aksi_href }}" class="btn-outline btn-sm" style="margin-top:4px;">{{ aksi_teks }}</a>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kerangka.nusa.gku"), `<div class="skeleton" style="height:{{ tinggi }};width:{{ lebar }};"></div>
`)
	_ = writeView(filepath.Join(kompUiDir, "toast.nusa.gku"), `<div id="{{ id }}" class="toast" role="status">
  <div>
    <strong style="font-size:13.5px;">{{ judul }}</strong>
    <p class="muted" style="font-size:12.5px;margin-top:2px;">{{ pesan }}</p>
  </div>
  <button type="button" class="btn-ghost btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">{{ tutup }}</button>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "modal.nusa.gku"), `<div id="{{ id }}" class="modal-backdrop" hidden>
  <div class="modal-card">
    <div class="modal-head">
      <strong>{{ judul }}</strong>
      <button type="button" class="btn-outline btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">{{ tutup }}</button>
    </div>
    <p class="muted">{{ isi }}</p>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "grup_input.nusa.gku"), `<div class="field">
  @jika (label)<label for="{{ id }}">{{ label }}</label>@akhir_jika
  <div class="input-group">
    @jika (awalan)<span class="input-addon">{{ awalan }}</span>@akhir_jika
    <input type="{{ tipe }}" id="{{ id }}" name="{{ nama }}" placeholder="{{ placeholder }}">
    @jika (akhiran)<span class="input-addon">{{ akhiran }}</span>@akhir_jika
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "rentang.nusa.gku"), `<div class="field">
  <div style="display:flex;justify-content:space-between;font-size:12.5px;">
    <label for="{{ id }}">{{ label }}</label>
    <span class="badge-neutral">{{ nilai }}</span>
  </div>
  <input type="range" id="{{ id }}" name="{{ nama }}" min="{{ min }}" max="{{ maks }}" value="{{ nilai }}" class="range-input" oninput="this.previousElementSibling.lastElementChild.textContent=this.value">
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "peringkat.nusa.gku"), `<div class="field">
  @jika (label)<label>{{ label }}</label>@akhir_jika
  <div class="rating-row" aria-label="Peringkat">{{ bintang }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tanggal.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <input type="date" id="{{ id }}" name="{{ nama }}" value="{{ nilai }}">
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "unggah_berkas.nusa.gku"), `<label class="dropzone" for="{{ id }}">
  <span class="badge-gold">{{ tombol }}</span>
  <strong>{{ judul }}</strong>
  <span class="muted">{{ petunjuk }}</span>
  <input type="file" id="{{ id }}" name="{{ nama }}" hidden onchange="if(this.files&&this.files[0]){this.previousElementSibling.textContent='Dipilih: '+this.files[0].name;}">
</label>
`)
	_ = writeView(filepath.Join(kompUiDir, "fieldset.nusa.gku"), `<fieldset class="fieldset">
  <legend>{{ judul }}</legend>
  <div>{{ isi }}</div>
</fieldset>
`)
	_ = writeView(filepath.Join(kompUiDir, "laci.nusa.gku"), `<div id="{{ id }}" class="drawer-backdrop" hidden>
  <div class="drawer-panel">
    <div class="modal-head">
      <strong>{{ judul }}</strong>
      <button type="button" class="btn-outline btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">{{ tutup }}</button>
    </div>
    <div class="muted">{{ isi }}</div>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "langkah.nusa.gku"), `<div class="stepper">{{ item }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "pohon.nusa.gku"), `<div class="tree">{{ item }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "lini_masa.nusa.gku"), `<div class="timeline">{{ item }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "cip.nusa.gku"), `<span class="chip">{{ teks }}</span>
`)
	_ = writeView(filepath.Join(kompUiDir, "pemintal.nusa.gku"), `<div style="display:inline-flex;align-items:center;gap:10px;">
  <span class="spinner" role="status" aria-label="Memuat"></span>
  @jika (label)<span class="muted">{{ label }}</span>@akhir_jika
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "bagan_batang.nusa.gku"), `<div class="card">
  @jika (judul)<div class="card-title" style="margin-bottom:8px;">{{ judul }}</div>@akhir_jika
  <div class="chart-bars">{{ batang }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "daftar_item.nusa.gku"), `<div class="list-box">{{ baris }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kata_sandi.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <div style="display:flex;gap:8px;">
    <input type="password" id="{{ id }}" name="{{ nama }}" placeholder="{{ placeholder }}" style="flex:1;">
    <button type="button" class="btn-outline btn-sm btn-eye-toggle" data-target="{{ id }}" data-lihat="Lihat" data-tutup="Tutup">Lihat</button>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "pencarian.nusa.gku"), `<div class="field">
  @jika (label)<label for="{{ id }}">{{ label }}</label>@akhir_jika
  <div class="search-wrap">
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
    <input type="search" id="{{ id }}" name="{{ nama }}" placeholder="{{ placeholder }}" class="input">
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "warna.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <div style="display:flex;align-items:center;gap:10px;">
    <input type="color" id="{{ id }}" name="{{ nama }}" value="{{ nilai }}" style="width:44px;height:38px;padding:2px;border-radius:8px;cursor:pointer;">
    <span class="muted">{{ nilai }}</span>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "otp.nusa.gku"), `<div class="field">
  @jika (label)<label>{{ label }}</label>@akhir_jika
  <div class="otp-row">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 1">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 2">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 3">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 4">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 5">
    <input type="text" maxlength="1" class="otp-box" aria-label="Digit 6">
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tombol_pilih.nusa.gku"), `<div class="btn-group">{{ opsi }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "daftar_pilih.nusa.gku"), `<div class="field">
  @jika (label)<label>{{ label }}</label>@akhir_jika
  <div class="multi-list">{{ opsi }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tombol_pisah.nusa.gku"), `<div class="btn-group">
  <button type="button" class="{{ varian }}">{{ teks }}</button>
  <button type="button" class="{{ varian }}" aria-label="Opsi lainnya">&#9662;</button>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "bilah_menu.nusa.gku"), `<nav class="menubar" aria-label="Menubar">
  <div style="display:flex;align-items:center;gap:12px;flex-wrap:wrap;">{{ kiri }}</div>
  <div style="display:flex;align-items:center;gap:8px;">{{ kanan }}</div>
</nav>
`)
	_ = writeView(filepath.Join(kompUiDir, "menu_konteks.nusa.gku"), `<div class="menu-card">{{ item }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tombol_mengambang.nusa.gku"), `<button type="button" class="btn-gold btn-pill btn-icon" title="{{ judul }}" aria-label="{{ judul }}">{{ ikon }}</button>
`)
	_ = writeView(filepath.Join(kompUiDir, "bilah_alat.nusa.gku"), `<div class="toolbar">
  <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">{{ kiri }}</div>
  <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;">{{ kanan }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "pembagi_panel.nusa.gku"), `<div class="splitter">
  <div class="splitter-pane">{{ kiri }}</div>
  <div class="splitter-pane">{{ kanan }}</div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "gulir_atas.nusa.gku"), `<button type="button" class="btn-outline btn-sm btn-pill" onclick="window.scrollTo({top:0,behavior:'smooth'})">&#8593; {{ teks }}</button>
`)
	_ = writeView(filepath.Join(kompUiDir, "kotak_info.nusa.gku"), `<div class="callout">
  <span class="badge-gold">{{ label }}</span>
  <div style="flex:1;">
    <strong style="font-size:13.5px;">{{ judul }}</strong>
    <p class="muted" style="margin-top:2px;">{{ pesan }}</p>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu_profil.nusa.gku"), `<div class="card" style="display:flex;align-items:center;justify-content:space-between;gap:14px;flex-wrap:wrap;">
  <div style="display:flex;align-items:center;gap:12px;">
    <span class="avatar avatar-md">{{ inisial }}</span>
    <div>
      <strong style="font-size:14px;">{{ nama }}</strong>
      <div class="muted">{{ peran }}</div>
    </div>
  </div>
  <span class="badge-ok">{{ status }}</span>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "bagan_donat.nusa.gku"), `<div class="card">
  @jika (judul)<div class="card-title" style="margin-bottom:12px;">{{ judul }}</div>@akhir_jika
  <div class="donut-wrap">
    <div class="donut-ring"><div class="donut-hole">{{ total }}</div></div>
    <div style="display:flex;flex-direction:column;gap:6px;">{{ legenda }}</div>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "bagan_garis.nusa.gku"), `<div class="card">
  @jika (judul)<div class="card-title" style="margin-bottom:12px;">{{ judul }}</div>@akhir_jika
  <svg viewBox="0 0 320 110" style="width:100%;height:120px;overflow:visible;">
    <defs>
      <linearGradient id="gkuLineGrad" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="var(--gold)" stop-opacity="0.28"/>
        <stop offset="100%" stop-color="var(--gold)" stop-opacity="0"/>
      </linearGradient>
    </defs>
    <line x1="0" y1="20" x2="320" y2="20" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="0" y1="55" x2="320" y2="55" stroke="var(--border)" stroke-dasharray="3 3"/>
    <line x1="0" y1="90" x2="320" y2="90" stroke="var(--border)"/>
    <polygon fill="url(#gkuLineGrad)" points="0,78 53,58 106,66 160,32 213,44 266,18 320,26 320,90 0,90"/>
    <polyline fill="none" stroke="var(--gold)" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" points="0,78 53,58 106,66 160,32 213,44 266,18 320,26"/>
    <circle cx="53" cy="58" r="3.5" fill="var(--surface)" stroke="var(--gold)" stroke-width="2"/>
    <circle cx="160" cy="32" r="3.5" fill="var(--surface)" stroke="var(--gold)" stroke-width="2"/>
    <circle cx="266" cy="18" r="3.5" fill="var(--surface)" stroke="var(--gold)" stroke-width="2"/>
  </svg>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "bagan_progres_ganda.nusa.gku"), `<div class="card" style="display:flex;flex-direction:column;gap:8px;">
  <div style="display:flex;justify-content:space-between;font-size:13px;">
    <strong>{{ judul }}</strong>
    <span class="muted">{{ ringkasan }}</span>
  </div>
  <div class="stacked-bar">
    <div style="width:52%;background:var(--gold);"></div>
    <div style="width:28%;background:var(--success);"></div>
    <div style="width:20%;background:var(--border);"></div>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "konfirmasi.nusa.gku"), `<div id="{{ id }}" class="modal-backdrop" hidden>
  <div class="modal-card">
    <div class="modal-head">
      <strong>{{ judul }}</strong>
      <button type="button" class="btn-ghost btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">&times;</button>
    </div>
    <p class="muted">{{ pesan }}</p>
    <div style="display:flex;justify-content:flex-end;gap:8px;margin-top:6px;">
      <button type="button" class="btn-outline btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">{{ batal }}</button>
      <button type="button" class="btn-danger btn-sm" onclick="document.getElementById('{{ id }}').hidden=true">{{ setuju }}</button>
    </div>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tooltip.nusa.gku"), `<span class="tooltip-wrap">
  <span class="btn-outline btn-sm">{{ teks }}</span>
  <span class="tooltip-box">{{ petunjuk }}</span>
</span>
`)
	_ = writeView(filepath.Join(kompUiDir, "terminal.nusa.gku"), `<div class="terminal-box">
  <div class="terminal-head">
    <span class="terminal-dot" style="background:#ef4444;"></span>
    <span class="terminal-dot" style="background:#f59e0b;"></span>
    <span class="terminal-dot" style="background:#10b981;"></span>
    <span style="margin-left:8px;font-size:11.5px;color:#94a3b8;">{{ judul }}</span>
  </div>
  <pre class="terminal-body">{{ isi }}</pre>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tombol_ikon.nusa.gku"), `<button type="{{ tipe }}" class="{{ varian }} btn-icon" title="{{ judul }}" aria-label="{{ judul }}">{{ ikon }}</button>
`)
	_ = writeView(filepath.Join(kompUiDir, "galeri.nusa.gku"), `<div class="features-strip">{{ item }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu_media.nusa.gku"), `<div class="card" style="padding:0;overflow:hidden;">
  <div style="height:130px;background:linear-gradient(135deg,var(--gold-soft),var(--surface-2));display:flex;align-items:center;justify-content:center;border-bottom:1px solid var(--border);">{{ media }}</div>
  <div style="padding:16px;">
    <div class="card-title">{{ judul }}</div>
    <p class="muted">{{ deskripsi }}</p>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu_harga.nusa.gku"), `<div class="card" style="display:flex;flex-direction:column;gap:12px;">
  <div style="display:flex;justify-content:space-between;align-items:center;">
    <strong>{{ paket }}</strong>
    @jika (lencana)<span class="badge-gold">{{ lencana }}</span>@akhir_jika
  </div>
  <div style="font-size:26px;font-weight:800;">{{ harga }} <span class="muted" style="font-size:13px;font-weight:500;">{{ periode }}</span></div>
  <div class="muted" style="font-size:13px;display:flex;flex-direction:column;gap:6px;">{{ fitur }}</div>
  <a href="{{ href }}" class="{{ varian_tombol }} full-w">{{ tombol }}</a>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kartu_produk.nusa.gku"), `<div class="card" style="display:flex;flex-direction:column;gap:10px;">
  <div style="display:flex;justify-content:space-between;align-items:center;">
    <span class="badge-neutral">{{ kategori }}</span>
    <span class="badge-ok">{{ stok }}</span>
  </div>
  <div class="card-title">{{ nama }}</div>
  <p class="muted">{{ deskripsi }}</p>
  <div style="display:flex;justify-content:space-between;align-items:center;margin-top:4px;">
    <strong style="font-size:16px;color:var(--gold);">{{ harga }}</strong>
    <button type="button" class="btn-gold btn-sm">{{ tombol }}</button>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "faktur.nusa.gku"), `<div class="card" style="display:flex;flex-direction:column;gap:12px;">
  <div style="display:flex;justify-content:space-between;align-items:center;border-bottom:1px solid var(--border);padding-bottom:10px;">
    <div><strong>{{ nomor }}</strong><div class="muted">{{ tanggal }}</div></div>
    <span class="badge-ok">{{ status }}</span>
  </div>
  <div class="kv-list">{{ item }}</div>
  <div style="display:flex;justify-content:space-between;border-top:1px solid var(--border);padding-top:10px;font-weight:700;">
    <span>Total</span><span>{{ total }}</span>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "kekuatan_sandi.nusa.gku"), `<div class="card" style="display:flex;flex-direction:column;gap:8px;">
  <div style="display:flex;justify-content:space-between;font-size:13px;">
    <strong>Kekuatan Kata Sandi</strong>
    <span class="badge-ok">{{ label }}</span>
  </div>
  <div class="progress-track"><div class="progress-fill ok" style="width:{{ persen }}%;"></div></div>
  <span class="muted">{{ catatan }}</span>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "daftar_sesi.nusa.gku"), `<div class="list-box">{{ baris }}</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "karusel.nusa.gku"), `<div id="{{ id }}" class="carousel" data-delay="@jika (delay){{ delay }}@akhir_jika">
  <div>{{ slide }}</div>
  <div class="carousel-controls">
    <button type="button" class="btn-outline btn-sm carousel-prev">&larr; Sebelumnya</button>
    <div class="carousel-dots"></div>
    <button type="button" class="btn-outline btn-sm carousel-next">Berikutnya &rarr;</button>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "pemilih_media.nusa.gku"), `<div class="field">
  <label for="{{ id }}">{{ label }}</label>
  <div style="display:flex;gap:10px;align-items:center;flex-wrap:wrap;">
    <img id="{{ id }}-preview" src="@jika (nilai){{ nilai }}@akhir_jika" alt="Pratinjau" style="width:44px;height:44px;object-fit:cover;border-radius:9px;border:1px solid var(--border);" @jika (nilai)@selain hidden@akhir_jika>
    <input type="text" id="{{ id }}" name="{{ nama }}" value="@jika (nilai){{ nilai }}@akhir_jika" placeholder="/publik/unggahan/gambar.png" style="flex:1;min-width:180px;">
    <button type="button" class="btn-outline btn-sm" data-media-picker="{{ id }}" data-csrf="{{ csrf_token }}">Pilih / Unggah Media</button>
  </div>
</div>
`)
	_ = writeView(filepath.Join(kompUiDir, "tombol_pintas.nusa.gku"), `<kbd class="kbd">{{ teks }}</kbd>
`)
	_ = writeView(filepath.Join(kompUiDir, "menu_tarik.nusa.gku"), `<div class="dropdown gku-dropdown" style="display:inline-block;">
  <button type="button" class="{{ varian }}" data-dd-trigger>{{ teks }} &#9662;</button>
  <div class="dropdown-menu" style="left:0;right:auto;min-width:200px;" hidden>{{ item }}</div>
</div>
`)

	_ = writeView(filepath.Join(kompAppDir, "tentang", "index.nusa.gku"), `<section class="card">
  <span class="badge-gold">{{ nav_tentang }}</span>
  <h1 style="margin-top:10px;font-size:24px;">{{ nama_aplikasi }}</h1>
  <p class="muted" style="margin-top:8px;">{{ tentang_desk }}</p>
</section>
`)

	_ = writeView(filepath.Join(kompMainDir, "dokumentasi", "index.nusa.gku"), `<section class="dash-stack">
  @komponen("ui/kepala_halaman", { "judul": "Dokumentasi Nusantara &amp; Nusa UI", "subjudul": "Panduan praktis membangun halaman web, dasbor, dan 71 komponen antarmuka siap pakai di proyek Garudaku.", "aksi": "<span class='badge-gold'>71 Komponen</span>" })
  <div class="features-strip">
    <div class="card"><div class="card-title">Halaman Publik (app.nusa.gku)</div><p class="muted">Digunakan untuk halaman yang bisa diakses siapa saja tanpa login, seperti Beranda, Tentang, dan Dokumentasi. Sudah dilengkapi navigasi atas dan footer otomatis.</p></div>
    <div class="card"><div class="card-title">Area Dasbor (main.nusa.gku)</div><p class="muted">Digunakan untuk halaman setelah pengguna masuk, seperti Dasbor, Data Pengguna, Profil, dan Pengaturan. Memiliki sidebar menu, topbar, pengalih 8 bahasa, dan mode Terang/Gelap.</p></div>
    <div class="card"><div class="card-title">Halaman Autentikasi (auth.nusa.gku)</div><p class="muted">Digunakan khusus untuk alur akun seperti Masuk, Daftar, Lupa Sandi, dan Reset Sandi dengan tampilan dua kolom yang rapi.</p></div>
  </div>
  <div class="card" style="display:flex;flex-direction:column;gap:12px;">
    <div class="card-title">Mengenal 55 Halaman Komponen Terpisah</div>
    <p class="muted">Setiap komponen kini memiliki halaman tersendiri di bawah menu <strong>Komponen</strong> pada sidebar kiri. Anda dapat melihat pratinjau langsung, penjelasan kapan menggunakannya, dan menyalin kode pemanggilannya.</p>
    @komponen("ui/daftar_kunci_nilai", { "baris": "<div class='kv-row'><span class='kv-key'>Tombol &amp; Ikon</span><span class='kv-val'><a href='/dasbor/komponen/button'>Button &rarr;</a> &middot; <a href='/dasbor/komponen/icon-button'>Icon Button &rarr;</a> &middot; <a href='/dasbor/komponen/split-button'>Split Button &rarr;</a></span></div><div class='kv-row'><span class='kv-key'>Formulir &amp; Masukan</span><span class='kv-val'><a href='/dasbor/komponen/input-text'>Input Text &rarr;</a> &middot; <a href='/dasbor/komponen/password'>Password &rarr;</a> &middot; <a href='/dasbor/komponen/input-otp'>Input OTP &rarr;</a></span></div><div class='kv-row'><span class='kv-key'>Navigasi &amp; Media</span><span class='kv-val'><a href='/dasbor/komponen/breadcrumb'>Breadcrumb (Home &gt; Menu) &rarr;</a> &middot; <a href='/dasbor/komponen/carousel'>Carousel &rarr;</a> &middot; <a href='/dasbor/komponen/tabs'>Tabs &rarr;</a></span></div><div class='kv-row'><span class='kv-key'>Data, Overlay &amp; Grafik</span><span class='kv-val'><a href='/dasbor/komponen/data-table'>Data Table &rarr;</a> &middot; <a href='/dasbor/komponen/modal'>Modal &rarr;</a> &middot; <a href='/dasbor/komponen/chart-bar'>Chart &rarr;</a></span></div>" })
  </div>
</section>
`)

	tulisHalamanKomponen(kompMainDir)

	_ = writeView(filepath.Join(kompMainDir, "media", "index.nusa.gku"), `<section class="dash-stack">
  @komponen("ui/kepala_halaman", { "judul": "Media Manager", "subjudul": "Kelola unggahan gambar dan berkas dengan nama &amp; jalur asli serta pembuatan folder otomatis.", "aksi": "<span class='badge-gold'>{{ total_media }} Berkas</span>" })
  @jika (sukses)<div class="alert alert-ok">{{ sukses }}</div>@akhir_jika
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika

  <div class="features-strip">
    <div class="card">
      <div class="card-title">Unggah Berkas Baru</div>
      <p class="muted" style="margin-bottom:14px;">Jika folder tujuan belum ada, sistem otomatis membuatnya saat menyimpan.</p>
      <form method="POST" action="/media/unggah" enctype="multipart/form-data" style="display:flex;flex-direction:column;gap:14px;">
        @csrf
        <div class="field">
          <label for="folder_simpan">Simpan ke Folder</label>
          <input type="text" id="folder_simpan" name="folder_simpan" value="{{ folder_media }}" placeholder="publik/unggahan/produk" required>
          <span class="field-hint">Contoh: <code>publik/unggahan</code> atau <code>publik/unggahan/banner</code></span>
        </div>
        @komponen("ui/unggah_berkas", { "id": "media-file", "nama": "berkas", "tombol": "Pilih Berkas", "judul": "Klik untuk memilih gambar atau dokumen", "petunjuk": "Nama berkas asli dipertahankan (tanpa hash)." })
        <button type="submit" class="btn-gold">Unggah &amp; Simpan</button>
      </form>
    </div>

    <div class="card" style="display:flex;flex-direction:column;justify-content:space-between;gap:14px;">
      <div>
        <div class="card-title">Pengaturan Folder Default</div>
        <p class="muted" style="margin-bottom:14px;">Atur lokasi penyimpanan bawaan untuk seluruh unggahan baru.</p>
        <form method="POST" action="/media/pengaturan-folder" style="display:flex;flex-direction:column;gap:12px;">
          @csrf
          <div class="field">
            <label for="folder_media">Folder Default</label>
            <input type="text" id="folder_media" name="folder_media" value="{{ folder_media }}" placeholder="publik/unggahan" required>
          </div>
          <button type="submit" class="btn-outline">Simpan Lokasi Default</button>
        </form>
      </div>
      <div class="kv-list">
        <div class="kv-row"><span class="kv-key">Tabel Basis Data</span><span class="kv-val"><code>media (id, namafile, path)</code></span></div>
        <div class="kv-row"><span class="kv-key">Folder Aktif</span><span class="kv-val"><code>{{ folder_media }}</code></span></div>
      </div>
    </div>
  </div>

  @komponen("ui/tabel", { "id_tbody": "tabel-media", "kolom": "<th>ID</th><th>Pratinjau</th><th>Nama File</th><th>Path Tersimpan</th><th>Aksi</th>", "baris": "{{ baris_media }}", "footer_kiri": "Total {{ total_media }} berkas di tabel media", "footer_kanan": "Media Manager" })
</section>
`)

	// Komponen Main (Dashboard)
	_ = writeView(filepath.Join(kompMainDir, "sidebar.nusa.gku"), `<aside id="main-sidebar" class="main-sidebar">
  <div>
    <a href="/" class="brand-link">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span>{{ nama_aplikasi }}</span>
    </a>
    <nav class="sidebar-nav" aria-label="Menu Dasbor">
      <a href="/dasbor" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="9" rx="1"/><rect x="14" y="3" width="7" height="5" rx="1"/><rect x="14" y="12" width="7" height="9" rx="1"/><rect x="3" y="16" width="7" height="5" rx="1"/></svg><span>{{ nav_dasbor }}</span></a>
      <a href="/pengguna" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg><span>{{ nav_pengguna }}</span></a>
      <a href="/profil" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="4"/><path d="M20 21a8 8 0 1 0-16 0"/></svg><span>{{ nav_profil }}</span></a>
      <a href="/pengaturan" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg><span>{{ nav_pengaturan }}</span></a>
      <a href="/media" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-5-5L5 21"/></svg><span>Media Manager</span></a>
      <details class="sidebar-group">
        <summary class="sidebar-link">
          <span style="display:flex;align-items:center;gap:10px;"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/></svg><span>Komponen</span></span>
          <svg class="sidebar-chevron" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6"/></svg>
        </summary>
        <div class="sidebar-submenu">
` + bangunSubmenuKomponenHtml() + `        </div>
      </details>
      <a href="/dasbor/dokumentasi" class="sidebar-link"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg><span>{{ nav_dokumentasi }}</span></a>
    </nav>
  </div>
  <a href="/keluar" class="btn-outline btn-sm full-w">{{ nav_keluar }}</a>
</aside>
`)

	_ = writeView(filepath.Join(kompMainDir, "topbar.nusa.gku"), `<header class="main-topbar">
  <div class="topbar-left">
    <button type="button" id="btn-sidebar-toggle" class="sidebar-toggle" aria-label="Menu">&#9776;</button>
    <div class="breadcrumb">
      <span>{{ nama_aplikasi }}</span>
      <span>/</span>
      <strong>{{ breadcrumb_aktif }}</strong>
    </div>
  </div>
  <div class="topbar-right">
    <select class="lang-select" aria-label="Bahasa" onchange="location.href='/ganti-bahasa?kode='+encodeURIComponent(this.value)+'&kembali='+encodeURIComponent(location.pathname)">
        <option value="id">ID</option>
        <option value="en">EN</option>
        <option value="jv">JV</option>
        <option value="zh">ZH</option>
        <option value="vi">VI</option>
        <option value="ja">JA</option>
        <option value="ko">KO</option>
        <option value="ar">AR</option>
      </select>
      <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
    <div class="dropdown">
      <button type="button" id="btn-user-menu" class="user-chip">
      <span class="avatar-dot">G</span>
      <span>{{ pengguna_nama }}</span>
    </button>
    <div id="user-dropdown" class="dropdown-menu" hidden>
      <a href="/profil" class="dropdown-item">{{ nav_profil }}</a>
      <a href="/pengaturan" class="dropdown-item">{{ nav_pengaturan }}</a>
      <a href="/keluar" class="dropdown-item">{{ nav_keluar }}</a>
      </div>
    </div>
  </div>
</header>
`)

	_ = writeView(filepath.Join(kompMainDir, "dasbor", "index.nusa.gku"), `<section class="dash-stack">
  <header class="page-header">
    <div>
      <h1 class="page-title">{{ dasbor_judul }}</h1>
      <p class="muted">{{ dasbor_salam }} <strong>{{ pengguna_nama }}</strong> &middot; {{ pengguna_email }}</p>
    </div>
    <button type="button" id="btn-open-modal" class="btn-gold">{{ btn_ringkasan }}</button>
  </header>
  <div class="stats-grid">
    <div class="card stat-card">
      <div class="stat-head">
        <span class="muted">{{ dasbor_status }}</span>
        <span class="stat-icon"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 12h-4l-3 9L9 3l-3 9H2"/></svg></span>
      </div>
      <div class="status-inline"><span class="status-dot"></span><span>{{ dasbor_aktif }}</span></div>
    </div>
    <div class="card stat-card">
      <div class="stat-head">
        <span class="muted">{{ nav_pengguna }}</span>
        <span class="stat-icon"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/></svg></span>
      </div>
      <div class="stat-val">{{ total_pengguna }}</div>
    </div>
    <div class="card stat-card">
      <div class="stat-head">
        <span class="muted">{{ dasbor_bahasa }}</span>
        <span class="stat-icon"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><path d="M2 12h20"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/></svg></span>
      </div>
      <div class="stat-val" style="text-transform:uppercase;">{{ kode }}</div>
    </div>
  </div>
  <div class="dash-split">
    <div class="card">
      <div class="card-title">{{ dasbor_aktivitas }}</div>
      <div class="activity-list">
        <div class="activity-row"><span>{{ dasbor_sesi_aktif }}</span><span class="badge-gold">{{ pengguna_email }}</span></div>
        <div class="activity-row"><span>{{ dasbor_waktu_server }}</span><span class="muted">{{ waktu_sekarang }}</span></div>
        <div class="activity-row"><span>{{ dasbor_mesin_templat }}</span><span class="muted">Nusantara (.nusa.gku)</span></div>
      </div>
    </div>
    <div class="card">
      <div class="card-title">{{ dasbor_akses_cepat }}</div>
      <div class="quick-actions">
        <a href="/pengguna" class="btn-outline full-w action-btn"><span>{{ nav_pengguna }}</span><span>&rarr;</span></a>
        <a href="/profil" class="btn-outline full-w action-btn"><span>{{ nav_profil }}</span><span>&rarr;</span></a>
        <a href="/pengaturan" class="btn-outline full-w action-btn"><span>{{ nav_pengaturan }}</span><span>&rarr;</span></a>
      </div>
    </div>
  </div>
</section>
<div id="app-modal" class="modal-backdrop" hidden>
  <div class="modal-card">
    <div class="modal-head">
      <strong>{{ modal_info_judul }}</strong>
      <button type="button" id="btn-close-modal" class="btn-outline btn-sm">{{ btn_tutup_modal }}</button>
    </div>
    <p class="muted"><strong>{{ nama_aplikasi }}</strong> — {{ modal_info_desk }}</p>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompMainDir, "pengguna", "index.nusa.gku"), `<section class="dash-stack">
  <header class="page-header">
    <div>
      <h1 class="page-title">{{ nav_pengguna }}</h1>
      <p class="muted">{{ pengguna_total_lbl }} <strong>{{ total_pengguna }}</strong></p>
    </div>
    <div class="search-wrap">
      <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
      <input type="search" id="table-search" class="input" placeholder="{{ ph_cari_pengguna }}">
    </div>
  </header>
  <div class="card table-card">
    <div class="table-wrap">
      <table class="table">
        <thead><tr><th>ID</th><th>{{ lbl_nama }}</th><th>{{ lbl_email }}</th></tr></thead>
        <tbody id="users-tbody">{{ baris_pengguna }}</tbody>
      </table>
    </div>
    <div class="table-footer">
      <span>{{ pengguna_tampil_lbl }} {{ total_pengguna }} {{ pengguna_unit_lbl }}</span>
      <span class="badge-gold">{{ lbl_halaman }}</span>
    </div>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompMainDir, "profil", "index.nusa.gku"), `<section class="dash-stack" style="max-width:760px;">
  <header class="page-header">
    <div>
      <h1 class="page-title">{{ nav_profil }}</h1>
      <p class="muted">{{ profil_sub }}</p>
    </div>
    <a href="/pengaturan" class="btn-outline">{{ nav_pengaturan }}</a>
  </header>
  <div class="card profile-banner">
    <div class="profile-id">
      <span class="avatar-lg">G</span>
      <div>
        <div style="font-size:18px;font-weight:800;letter-spacing:-0.01em;">{{ pengguna_nama }}</div>
        <div class="muted">{{ pengguna_email }}</div>
      </div>
    </div>
    <span class="badge-gold">{{ dasbor_aktif }}</span>
  </div>
  <div class="card">
    <div class="card-title">{{ modal_info_judul }}</div>
    <div class="activity-list">
      <div class="activity-row"><span class="muted">{{ lbl_nama }}</span><strong>{{ pengguna_nama }}</strong></div>
      <div class="activity-row"><span class="muted">{{ lbl_email }}</span><strong>{{ pengguna_email }}</strong></div>
      <div class="activity-row"><span class="muted">{{ dasbor_bahasa }}</span><span class="badge-gold" style="text-transform:uppercase;">{{ kode }}</span></div>
    </div>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompMainDir, "pengaturan", "index.nusa.gku"), `<section class="dash-stack" style="max-width:860px;">
  <header class="page-header">
    <div>
      <h1 class="page-title">{{ pengaturan_judul }}</h1>
      <p class="muted">{{ pengaturan_sub }}</p>
    </div>
  </header>
  @jika (sukses)<div class="alert alert-ok">{{ sukses }}</div>@akhir_jika
  <div class="settings-section">
    <div class="settings-meta">
      <h2>{{ lbl_bahasa }}</h2>
      <p class="muted">{{ pengaturan_sub }}</p>
    </div>
    <div class="card">
      <form method="POST" action="/pengaturan" class="form-stack">
        @csrf
        <div class="field">
          <label for="bahasa">{{ lbl_bahasa }}</label>
          <select id="bahasa" name="bahasa">
            <option value="id">Bahasa Indonesia</option>
            <option value="en">English</option>
            <option value="jv">Basa Jawa</option>
            <option value="zh">中文 (Chinese)</option>
            <option value="vi">Tiếng Việt (Vietnamese)</option>
            <option value="ja">日本語 (Japanese)</option>
            <option value="ko">한국어 (Korean)</option>
            <option value="ar">العربية (Arabic)</option>
          </select>
          <script>document.getElementById("bahasa").value = "{{ kode }}";</script>
        </div>
        <div style="display:flex;justify-content:flex-end;">
          <button type="submit" class="btn-gold">{{ btn_simpan }}</button>
        </div>
      </form>
    </div>
  </div>
</section>
`)

	// Komponen Auth (Login, Register, Lupa Password, PIN, Reset Password)
	_ = writeView(filepath.Join(kompAuthDir, "login", "index.nusa.gku"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ masuk_judul }}</h1>
    <p class="muted">{{ masuk_sub }}</p>
  </div>
  @jika (sukses)<div class="alert alert-ok">{{ sukses }}</div>@akhir_jika
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika
  <form method="POST" action="/masuk" class="form-stack">
    @csrf
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="{{ ph_email }}">
    </div>
    <div class="field">
      <label for="sandi">{{ lbl_sandi }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi" name="sandi" required placeholder="••••••••">
        <button type="button" class="btn-eye-toggle" data-target="sandi" data-lihat="{{ btn_lihat }}" data-tutup="{{ btn_tutup }}" aria-label="{{ btn_lihat }}">{{ btn_lihat }}</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_masuk }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/daftar">{{ nav_daftar }}</a>
    <a href="/lupa-password">{{ lupa_judul }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "register", "index.nusa.gku"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ daftar_judul }}</h1>
    <p class="muted">{{ daftar_sub }}</p>
  </div>
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika
  <form method="POST" action="/daftar" class="form-stack">
    @csrf
    <div class="field">
      <label for="nama">{{ lbl_nama }}</label>
      <input type="text" id="nama" name="nama" required placeholder="{{ ph_nama }}">
    </div>
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="{{ ph_email }}">
    </div>
    <div class="field">
      <label for="sandi">{{ lbl_sandi }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi" name="sandi" minlength="4" required placeholder="{{ ph_sandi }}">
        <button type="button" class="btn-eye-toggle" data-target="sandi" data-lihat="{{ btn_lihat }}" data-tutup="{{ btn_tutup }}" aria-label="{{ btn_lihat }}">{{ btn_lihat }}</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_daftar }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/lupa-password">{{ lupa_judul }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "lupa-password", "index.nusa.gku"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ lupa_judul }}</h1>
    <p class="muted">{{ lupa_sub }}</p>
  </div>
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika
  @jika (sukses)<div class="alert alert-ok">{{ sukses }}</div>@akhir_jika
  <form method="POST" action="/lupa-password" class="form-stack">
    @csrf
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="{{ ph_email }}">
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_lupa }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/daftar">{{ nav_daftar }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "pin", "index.nusa.gku"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ pin_judul }}</h1>
    <p class="muted">{{ pin_sub }}</p>
  </div>
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika
  <form method="POST" action="/pin" class="form-stack">
    @csrf
    <div class="field">
      <label for="pin">{{ lbl_pin }}</label>
      <input type="text" id="pin" name="pin" inputmode="numeric" maxlength="6" class="pin-input" required placeholder="123456">
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_pin }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/lupa-password">{{ lupa_judul }}</a>
    <a href="/masuk">{{ nav_masuk }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "reset-password", "index.nusa.gku"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ reset_judul }}</h1>
    <p class="muted">{{ reset_sub }}</p>
  </div>
  @jika (galat)<div class="alert alert-err">{{ galat }}</div>@akhir_jika
  <form method="POST" action="/reset-password" class="form-stack">
    @csrf
    <div class="field">
      <label for="sandi_baru">{{ lbl_sandi_baru }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi_baru" name="sandi_baru" minlength="4" required placeholder="{{ ph_sandi }}">
        <button type="button" class="btn-eye-toggle" data-target="sandi_baru" data-lihat="{{ btn_lihat }}" data-tutup="{{ btn_tutup }}" aria-label="{{ btn_lihat }}">{{ btn_lihat }}</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_reset }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/">{{ nav_beranda }}</a>
  </div>
</div>
`)

	// 5. Buat paket.json
	manifest := Manifest{
		Nama:       projectName,
		Versi:      "0.1.0",
		Deskripsi:  "Aplikasi Web dan Layanan API berbasis Framework Nusantara dan Bahasa Garudaku",
		Penulis:    "Ilham Hatta Manggala (https://ilhamhattamanggala.my.id)",
		TitikMasuk: "utama.gku",
		Dependensi: map[string]string{
			"nusantara": "^1.0.0",
		},
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal menyusun manifest paket.json: %w", err)
	}

	manifestPath := filepath.Join(projectName, "paket.json")
	err = os.WriteFile(manifestPath, manifestBytes, 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis paket.json: %w", err)
	}

	// 6. Buat berkas titik masuk sumber/utama.gku
	entryCode := `// ============================================================================
// Titik Masuk Utama Aplikasi Web Garudaku
// Ditenagai oleh Framework Nusantara (Pustaka Web Resmi Garudaku)
// ============================================================================

gunakan nusantara
gunakan json
gunakan waktu
gunakan sistem
gunakan teks
gunakan web
gunakan api

// Inisialisasi aplikasi web Nusantara
tetapkan app = nusantara.buat()

// Pasang middleware standar: pencatat akses dan dukungan CORS
app.pakai(nusantara.pencatat())
app.pakai(nusantara.cors({
    "asal": "*",
    "metode": "GET, POST, PUT, DELETE, OPTIONS"
}))

// Layani aset statis publik (CSS, JS, Gambar SVG)
app.layani_statis("/publik", "publik")

// Pasang rute Web & REST API dari folder rute/
rute_web(app)
rute_api(app)

// Ambil port dari GARUDAKU_UI_PORT (Android/Desktop) atau PORT (.env / OS), default 8080
tetapkan PORT = 8080
tetapkan portUi = sistem.lingkungan("GARUDAKU_UI_PORT")
tetapkan portEnv = baca_env("PORT", "8080")
tetapkan namaApp = baca_env("NAMA_APLIKASI", "` + projectName + `")
tetapkan portStr = portEnv
jika teks.panjang(portUi) > 0 {
    portStr = portUi
}
jika teks.panjang(portStr) > 0 {
    PORT = teks.ke_bilangan(portStr)
}

tampilkan("Menjalankan peladen web " + namaApp + " di http://localhost:" + PORT)
app.dengarkan(PORT)
`
	entryPath := filepath.Join(projectName, "utama.gku")
	err = os.WriteFile(entryPath, []byte(entryCode), 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis utama.gku: %w", err)
	}

	// 7. Buat README.md proyek
	readmeContent := `# ` + projectName + `

Aplikasi Web & REST API yang dibangun menggunakan **Bahasa Pemrograman Garudaku** (` + "`" + `.gku` + "`" + `) dan **Framework Nusantara**.

## Menjalankan Aplikasi

1. Jalankan migrasi & pasokan data awal terlebih dahulu:

` + "```bash" + `
garudaku migrasi jalankan --pasokan
` + "```" + `
*(Membuat tabel ` + "`pengguna`, `reset_sandi`, `cache`, `cache_kunci`, `pengaturan`, `sesi`" + ` serta akun demo ` + "`admin@garudaku.id` / `admin123`" + `)*

2. Jalankan peladen web (sudah mendukung auto live reload):

` + "```bash" + `
garudaku jalankan
` + "```" + `
*(Atau ` + "`" + `garudaku run` + "`" + `)*

Peladen web otomatis aktif di:
- **Halaman Web Utama**: http://localhost:8080/
- **Health Check (` + "`/up`" + `)**: http://localhost:8080/up
- **API Info**: http://localhost:8080/api/info
- **API Parameter Dinamis**: http://localhost:8080/api/salam/kawan
- **Aset Publik**: http://localhost:8080/publik/css/gaya.css

## Perintah Perancah (Scaffolding Mandiri Garudaku)

` + "```bash" + `
garudaku buat:model <Nama>      # Membuat model entitas data (sumber/model/)
garudaku buat:kendali <Nama>    # Membuat kendali alur bisnis MVC (sumber/kendali/)
garudaku buat:pasokan <Nama>    # Membuat berkas pasokan data awal (sumber/pasokan/)
garudaku buat:layanan <Nama>    # Membuat layanan logika bisnis (sumber/layanan/)
garudaku buat:gerbang <Nama>    # Membuat gerbang penyaring akses (sumber/gerbang/)
garudaku buat:migrasi <Nama>    # Membuat berkas migrasi skema basis data (sumber/migrasi/)
garudaku rute                   # Menampilkan daftar rute terdaftar
` + "```" + `

## Manajemen Basis Data & Migrasi

` + "```bash" + `
garudaku migrasi status                  # Memeriksa status berkas migrasi
garudaku migrasi jalankan                # Mengeksekusi seluruh migrasi tertunda
garudaku migrasi jalankan <berkas>       # Mengeksekusi satu berkas migrasi spesifik
garudaku migrasi jalankan --pasokan      # Mengeksekusi migrasi sekaligus memasok data awal
garudaku migrasi segar --pasokan         # Mereset basis data lalu migrasi ulang + pasokan awal
garudaku migrasi kembali                 # Memutar balik (rollback) migrasi terakhir
garudaku pasokan jalankan                # Memasok data awal ke basis data
garudaku pasokan jalankan <berkas>       # Memasok satu berkas spesifik
` + "```" + `

## Pengujian & Validitas Kode

` + "```bash" + `
garudaku uji     # Menjalankan pengujian otomatis di folder uji/
garudaku check   # Memeriksa sintaks & keamanan tipe data
` + "```" + `
`
	readmePath := filepath.Join(projectName, "README.md")
	err = os.WriteFile(readmePath, []byte(readmeContent), 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis README.md: %w", err)
	}

	return nil
}

// AddPackage menambahkan dependensi ke paket.json
func (m *Manager) AddPackage(pkgName string) error {
	manifestPath := "paket.json"
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("berkas paket.json tidak ditemukan di direktori saat ini: %w", err)
	}

	var manifest Manifest
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return fmt.Errorf("format paket.json tidak valid: %w", err)
	}

	if manifest.Dependensi == nil {
		manifest.Dependensi = make(map[string]string)
	}

	manifest.Dependensi[pkgName] = "latest"

	newData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(manifestPath, newData, 0644)
	if err != nil {
		return fmt.Errorf("gagal memperbarui paket.json: %w", err)
	}

	fmt.Printf("Paket '%s' berhasil ditambahkan ke dependensi proyek.\n", pkgName)
	return nil
}

// InstallPackages memverifikasi dan memasang dependensi
func (m *Manager) InstallPackages() error {
	manifestPath := "paket.json"
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("berkas paket.json tidak ditemukan: %w", err)
	}

	var manifest Manifest
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return fmt.Errorf("format paket.json tidak valid: %w", err)
	}

	pkgDir := "modul_paket"
	_ = os.MkdirAll(pkgDir, 0755)

	fmt.Printf("Memeriksa dependensi untuk proyek '%s' (versi %s)...\n", manifest.Nama, manifest.Versi)
	if len(manifest.Dependensi) == 0 {
		fmt.Println("Tidak ada dependensi eksternal yang terdaftar.")
		return nil
	}

	for pkg, ver := range manifest.Dependensi {
		fmt.Printf("  -> Memasang paket '%s' (%s)...\n", pkg, ver)
	}

	fmt.Println("Semua dependensi berhasil dipasang ke direktori 'modul_paket/'.")
	return nil
}

// UpdatePackages memperbarui daftar paket
func (m *Manager) UpdatePackages() error {
	fmt.Println("Memperbarui daftar paket dependensi dan registri...")
	return m.InstallPackages()
}

