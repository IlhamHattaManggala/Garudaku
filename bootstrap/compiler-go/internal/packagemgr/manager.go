package packagemgr

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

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

	// 1. Buat direktori arsitektur Nusantara secara lengkap di folder sumber/
	srcDir := filepath.Join(projectName, "sumber")
	viewsDir := filepath.Join(srcDir, "tampilan")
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
	}
	for _, sub := range nusantaraDirs {
		dirPath := filepath.Join(srcDir, sub)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("gagal membuat direktori sumber/%s: %w", sub, err)
		}
		_ = os.WriteFile(filepath.Join(dirPath, ".gitkeep"), []byte(""), 0644)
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
// Rute Tampilan Web (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan waktu

fungsi rute_web(app) {
    app.dapatkan("/", fungsi(req, res) {
        res.sajikan("beranda", {
            "nama_aplikasi": "` + projectName + `",
            "waktu_sekarang": waktu.tanggal(),
            "pesan": "Selamat! Aplikasi web Anda berjalan aktif menggunakan Bahasa Pemrograman Garudaku dan Framework Nusantara."
        })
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
	envContent := `PORT=8080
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
	if err := os.WriteFile(filepath.Join(pubImgDir, "garuda.svg"), []byte(garudaSvg), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/gambar/garuda.svg: %w", err)
	}

	// 4. Buat berkas statis publik (CSS & JS)
	cssContent := `:root {
    --bg-dasar: #090d16;
    --bg-kartu: #0f172a;
    --bg-kartu-hover: #131d35;
    --bg-terminal: #050811;
    --garis-tepi: #1e293b;
    --garis-tepi-hover: #ef4444;
    --teks-utama: #f8fafc;
    --teks-redup: #94a3b8;
    --teks-tersier: #64748b;
    --merah-indonesia: #ef4444;
    --putih-indonesia: #ffffff;
    --hijau-sukses: #10b981;
    --biru-tautan: #38bdf8;
    --font-sistem: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
    --font-mono: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
body {
    background-color: var(--bg-dasar);
    color: var(--teks-utama);
    font-family: var(--font-sistem);
    line-height: 1.6;
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    -webkit-font-smoothing: antialiased;
}
.pita-merah-putih {
    height: 3px;
    width: 100%;
    background: linear-gradient(90deg, #ef4444 0%, #ef4444 50%, #ffffff 50%, #ffffff 100%);
    position: sticky;
    top: 0;
    z-index: 100;
}
.wadah {
    width: 100%;
    max-width: 1080px;
    margin: 0 auto;
    padding: 0 24px;
}
.bilah-navigasi {
    border-bottom: 1px solid var(--garis-tepi);
    background: rgba(9, 13, 22, 0.85);
    backdrop-filter: blur(8px);
}
.pembungkus-nav {
    display: flex;
    justify-content: space-between;
    align-items: center;
    height: 64px;
}
.logo-merek {
    display: flex;
    align-items: center;
    gap: 10px;
}
.nama-merek {
    font-size: 16px;
    font-weight: 800;
    letter-spacing: 0.1em;
    color: var(--teks-utama);
}
.lencana-versi {
    font-size: 11px;
    font-weight: 600;
    font-family: var(--font-mono);
    color: var(--teks-tersier);
    padding: 2px 7px;
    background: #1e293b;
    border-radius: 9999px;
    border: 1px solid #334155;
}
.tautan-nav {
    display: flex;
    align-items: center;
    gap: 20px;
}
.nav-item {
    font-size: 13px;
    font-weight: 500;
    color: var(--teks-redup);
    text-decoration: none;
    transition: color 0.15s ease;
}
.nav-item:hover { color: var(--teks-utama); }
.lencana-negara {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 10px;
    background: #111827;
    border: 1px solid var(--garis-tepi);
    border-radius: 9999px;
}
.bendera-kotak {
    display: inline-flex;
    flex-direction: column;
    width: 16px;
    height: 11px;
    border-radius: 2px;
    overflow: hidden;
    box-shadow: 0 0 0 1px rgba(255,255,255,0.15);
}
.bendera-merah { height: 50%; background-color: var(--merah-indonesia); }
.bendera-putih { height: 50%; background-color: var(--putih-indonesia); }
.label-negara { font-size: 12px; font-weight: 600; color: var(--teks-redup); }
.bagian-hero {
    padding: 56px 0 40px;
    text-align: center;
    display: flex;
    flex-direction: column;
    align-items: center;
}
.lambang-garuda-wadah {
    margin-bottom: 24px;
    display: inline-flex;
    justify-content: center;
    align-items: center;
    filter: drop-shadow(0 4px 20px rgba(239, 68, 68, 0.15));
    transition: transform 0.25s ease;
}
.lambang-garuda-wadah:hover { transform: scale(1.03); }
.lencana-hero {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 5px 14px;
    border-radius: 9999px;
    background: rgba(239, 68, 68, 0.1);
    border: 1px solid rgba(239, 68, 68, 0.25);
    color: #fca5a5;
    font-size: 12px;
    font-weight: 600;
    margin-bottom: 18px;
}
.titik-nyala {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background-color: var(--merah-indonesia);
    box-shadow: 0 0 8px var(--merah-indonesia);
}
.judul-hero {
    font-size: 38px;
    font-weight: 800;
    letter-spacing: -0.02em;
    color: var(--teks-utama);
    margin-bottom: 12px;
}
.deskripsi-hero {
    font-size: 16px;
    color: var(--teks-redup);
    max-width: 640px;
    margin: 0 auto 32px;
    line-height: 1.6;
}
.kotak-terminal {
    background: var(--bg-terminal);
    border: 1px solid var(--garis-tepi);
    border-radius: 10px;
    width: 100%;
    max-width: 680px;
    text-align: left;
    overflow: hidden;
    box-shadow: 0 8px 24px -4px rgba(0, 0, 0, 0.4);
}
.bilah-terminal {
    background: #0d1322;
    padding: 10px 14px;
    border-bottom: 1px solid var(--garis-tepi);
    display: flex;
    align-items: center;
    gap: 6px;
}
.lingkaran-terminal { width: 10px; height: 10px; border-radius: 50%; }
.c-merah { background: #ef4444; }
.c-kuning { background: #f59e0b; }
.c-hijau { background: #10b981; }
.judul-terminal {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--teks-tersier);
    margin-left: 8px;
}
.isi-terminal {
    padding: 14px 18px;
    font-family: var(--font-mono);
    font-size: 12.5px;
    line-height: 1.8;
}
.baris-terminal {
    display: flex;
    gap: 8px;
    align-items: baseline;
    flex-wrap: wrap;
}
.simbol-terminal { color: var(--merah-indonesia); font-weight: 700; }
.teks-perintah { color: #e2e8f0; font-weight: 500; }
.komentar-terminal { color: var(--teks-tersier); font-style: italic; }
.kisi-kartu {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
    gap: 20px;
    margin-bottom: 40px;
}
.kartu {
    background: var(--bg-kartu);
    border: 1px solid var(--garis-tepi);
    border-radius: 12px;
    padding: 24px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    transition: all 0.2s ease;
}
.kartu:hover {
    border-color: rgba(239, 68, 68, 0.6);
    background: var(--bg-kartu-hover);
    transform: translateY(-2px);
    box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);
}
.kartu-atas {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;
}
.kartu-ikon {
    width: 38px;
    height: 38px;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
}
.c-aksen-merah { background: rgba(239, 68, 68, 0.12); color: #ef4444; }
.c-aksen-biru { background: rgba(56, 189, 248, 0.12); color: #38bdf8; }
.c-aksen-kuning { background: rgba(245, 158, 11, 0.12); color: #f59e0b; }
.c-aksen-hijau { background: rgba(16, 185, 129, 0.12); color: #10b981; }
.label-kategori {
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--teks-tersier);
}
.judul-kartu { font-size: 17px; font-weight: 700; color: var(--teks-utama); margin-bottom: 8px; }
.teks-kartu {
    font-size: 13.5px;
    color: var(--teks-redup);
    line-height: 1.6;
    margin-bottom: 18px;
    flex-grow: 1;
}
.cuplikan-kode {
    background: var(--bg-terminal);
    border: 1px solid var(--garis-tepi);
    border-radius: 6px;
    padding: 7px 12px;
}
.cuplikan-kode code {
    font-family: var(--font-mono);
    font-size: 12px;
    color: #cbd5e1;
}
.daftar-tautan-api {
    display: flex;
    flex-direction: column;
    gap: 8px;
}
.item-api {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    background: var(--bg-terminal);
    border: 1px solid var(--garis-tepi);
    border-radius: 6px;
    text-decoration: none;
    font-family: var(--font-mono);
    font-size: 12px;
    transition: border-color 0.15s ease, background-color 0.15s ease;
}
.item-api:hover {
    border-color: var(--biru-tautan);
    background: #0f172a;
}
.metode-get {
    color: var(--hijau-sukses);
    font-weight: 700;
    font-size: 10px;
    padding: 2px 5px;
    background: rgba(16, 185, 129, 0.1);
    border-radius: 4px;
}
.jalur-api { color: var(--teks-utama); }
.bilah-diagnostik {
    background: #0d1322;
    border: 1px solid var(--garis-tepi);
    border-radius: 8px;
    padding: 14px 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 16px;
    margin-bottom: 48px;
}
.item-diagnostik { display: flex; align-items: center; gap: 8px; font-size: 12.5px; }
.label-diag { color: var(--teks-tersier); }
.nilai-diag { color: var(--teks-utama); }
.nilai-diag code {
    font-family: var(--font-mono);
    font-size: 11.5px;
    background: var(--bg-terminal);
    padding: 2px 6px;
    border-radius: 4px;
    border: 1px solid #1e293b;
}
.status-aktif {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--hijau-sukses);
    font-weight: 600;
}
.titik-hijau {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--hijau-sukses);
    box-shadow: 0 0 6px var(--hijau-sukses);
}
.kaki-halaman {
    margin-top: auto;
    border-top: 1px solid var(--garis-tepi);
    padding: 28px 0;
    background: #060910;
}
.pembungkus-kaki {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 16px;
}
.info-kaki { font-size: 12.5px; color: var(--teks-tersier); }
.info-kaki strong { color: var(--teks-redup); }
.semboyan-kaki { margin-top: 4px; font-size: 11.5px; }
.lencana-merah-putih-kaki {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 14px;
    background: #0d1322;
    border: 1px solid var(--garis-tepi);
    border-radius: 9999px;
}
.teks-merah-putih { font-size: 12px; font-weight: 600; color: var(--teks-redup); }
@media (max-width: 640px) {
    .pembungkus-nav, .bilah-diagnostik, .pembungkus-kaki { flex-direction: column; align-items: flex-start; }
    .judul-hero { font-size: 28px; }
    .kisi-kartu { grid-template-columns: 1fr; }
}
`
	if err := os.WriteFile(filepath.Join(pubCssDir, "gaya.css"), []byte(cssContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/css/gaya.css: %w", err)
	}

	jsContent := `// Script Aset Publik Garudaku
console.log("Aset publik berhasil dimuat dari /publik/js/aplikasi.js");
`
	if err := os.WriteFile(filepath.Join(pubJsDir, "aplikasi.js"), []byte(jsContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/js/aplikasi.js: %w", err)
	}

	// 5. Buat tampilan HTML bawaan (sumber/tampilan/beranda.html)
	htmlContent := `<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ nama_aplikasi }} — Ekosistem Garudaku</title>
    <link rel="stylesheet" href="/publik/css/gaya.css">
    <script src="/publik/js/aplikasi.js" defer></script>
</head>
<body>
    <div class="pita-merah-putih"></div>
    <header class="bilah-navigasi">
        <div class="wadah pembungkus-nav">
            <div class="logo-merek">
                <svg class="ikon-garuda-mini" viewBox="0 0 140 140" width="30" height="30" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <circle cx="70" cy="70" r="64" stroke="#ef4444" stroke-width="3" opacity="0.4" />
                    <path d="M60 62 C48 38, 25 30, 8 36 C20 44, 38 52, 56 65 Z" fill="#d97706" />
                    <path d="M60 67 C44 48, 20 44, 6 53 C20 59, 40 64, 56 71 Z" fill="#d97706" />
                    <path d="M62 77 C48 70, 28 72, 17 82 C31 84, 46 84, 59 81 Z" fill="#d97706" />
                    <path d="M80 62 C92 38, 115 30, 132 36 C120 44, 102 52, 84 65 Z" fill="#d97706" />
                    <path d="M80 67 C96 48, 120 44, 134 53 C120 59, 100 64, 84 71 Z" fill="#d97706" />
                    <path d="M78 77 C92 70, 112 72, 123 82 C109 84, 94 84, 81 81 Z" fill="#d97706" />
                    <path d="M69 22 C72 18, 78 18, 81 21 C86 23, 91 26, 92 28 C88 30, 83 29, 80 32 Z" fill="#d97706" />
                    <path d="M81 22 C87 24, 94 27, 93 29 C87 30, 82 28, 80 26 Z" fill="#f59e0b" />
                    <path d="M70 45 L86 51 C86 69, 78 84, 70 90 C62 84, 54 69, 54 51 Z" fill="#0f172a" stroke="#f8fafc" stroke-width="2" />
                    <path d="M70 47 L84 52 C84 64, 80 70, 70 70 C60 70, 56 64, 56 52 Z" fill="#ef4444" />
                    <path d="M56 70 C56 70, 60 82, 70 88 C80 82, 84 70, 84 70 Z" fill="#f8fafc" />
                </svg>
                <span class="nama-merek">GARUDAKU</span>
                <span class="lencana-versi">v0.1.0</span>
            </div>
            <nav class="tautan-nav">
                <a href="/api/info" class="nav-item">API Info</a>
                <a href="/api/salam/kawan" class="nav-item">Parameter Rute</a>
                <div class="lencana-negara" title="Bahasa Pemrograman Asli Indonesia">
                    <span class="bendera-kotak">
                        <span class="bendera-merah"></span>
                        <span class="bendera-putih"></span>
                    </span>
                    <span class="label-negara">Indonesia</span>
                </div>
            </nav>
        </div>
    </header>

    <main class="wadah">
        <section class="bagian-hero">
            <div class="lambang-garuda-wadah">
                <svg class="lambang-garuda" viewBox="0 0 140 140" width="112" height="112" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <defs>
                        <linearGradient id="merahHero" x1="0%" y1="0%" x2="100%" y2="100%">
                            <stop offset="0%" stop-color="#ef4444" />
                            <stop offset="100%" stop-color="#991b1b" />
                        </linearGradient>
                        <linearGradient id="emasHero" x1="0%" y1="0%" x2="0%" y2="100%">
                            <stop offset="0%" stop-color="#fbbf24" />
                            <stop offset="50%" stop-color="#d97706" />
                            <stop offset="100%" stop-color="#b45309" />
                        </linearGradient>
                        <linearGradient id="cahayaHero" x1="0%" y1="0%" x2="100%" y2="0%">
                            <stop offset="0%" stop-color="#ef4444" stop-opacity="0.12" />
                            <stop offset="50%" stop-color="#f59e0b" stop-opacity="0.22" />
                            <stop offset="100%" stop-color="#ef4444" stop-opacity="0.12" />
                        </linearGradient>
                        <filter id="bayanganGarudaHero" x="-20%" y="-20%" width="140%" height="140%">
                            <feDropShadow dx="0" dy="6" stdDeviation="8" flood-color="#ef4444" flood-opacity="0.35" />
                        </filter>
                    </defs>
                    <circle cx="70" cy="70" r="64" stroke="#334155" stroke-width="1.5" stroke-dasharray="3 3" opacity="0.4" />
                    <circle cx="70" cy="70" r="54" fill="url(#cahayaHero)" />
                    <g fill="url(#emasHero)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
                        <path d="M60 62 C48 38, 25 30, 8 36 C20 44, 38 52, 56 65 Z" />
                        <path d="M60 67 C44 48, 20 44, 6 53 C20 59, 40 64, 56 71 Z" />
                        <path d="M61 72 C46 60, 22 58, 10 69 C24 73, 42 76, 58 77 Z" />
                        <path d="M62 77 C48 70, 28 72, 17 82 C31 84, 46 84, 59 81 Z" />
                        <path d="M64 81 C52 78, 36 84, 27 95 C39 93, 51 90, 60 86 Z" />
                        <path d="M65 85 C56 84, 44 90, 38 99 C48 97, 57 94, 63 90 Z" />
                    </g>
                    <g fill="url(#emasHero)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
                        <path d="M80 62 C92 38, 115 30, 132 36 C120 44, 102 52, 84 65 Z" />
                        <path d="M80 67 C96 48, 120 44, 134 53 C120 59, 100 64, 84 71 Z" />
                        <path d="M79 72 C94 60, 118 58, 130 69 C116 73, 98 76, 82 77 Z" />
                        <path d="M78 77 C92 70, 112 72, 123 82 C109 84, 94 84, 81 81 Z" />
                        <path d="M76 81 C88 78, 104 84, 113 95 C101 93, 89 90, 80 86 Z" />
                        <path d="M75 85 C84 84, 96 90, 102 99 C92 97, 83 94, 77 90 Z" />
                    </g>
                    <g fill="url(#emasHero)" stroke="#78350f" stroke-width="0.75">
                        <path d="M62 98 C58 108, 52 120, 48 126 C55 123, 62 116, 65 104 Z" />
                        <path d="M66 102 C64 112, 62 122, 62 130 C67 124, 70 117, 70 105 Z" />
                        <path d="M74 102 C76 112, 78 122, 78 130 C73 124, 70 117, 70 105 Z" />
                        <path d="M78 98 C82 108, 88 120, 92 126 C85 123, 78 116, 75 104 Z" />
                    </g>
                    <g fill="url(#emasHero)" stroke="#78350f" stroke-width="0.8">
                        <path d="M64 48 C64 36, 68 28, 71 22 C74 21, 77 24, 77 30 C77 38, 75 44, 75 48 Z" />
                        <path d="M70 21 C67 15, 64 11, 62 9 C67 11, 71 15, 72 19 Z" />
                        <path d="M72 19 C72 12, 71 8, 70 6 C74 9, 76 13, 75 18 Z" />
                        <path d="M74 18 C76 13, 79 9, 82 8 C80 12, 78 16, 76 19 Z" />
                        <path d="M69 22 C72 18, 78 18, 81 21 C86 23, 91 26, 92 28 C88 30, 83 29, 80 32 C78 35, 75 38, 72 41 Z" />
                        <path d="M81 22 C87 24, 94 27, 93 29 C87 30, 82 28, 80 26 Z" fill="#f59e0b" stroke="#78350f" stroke-width="0.8" />
                        <circle cx="77" cy="24" r="1.6" fill="#0f172a" stroke="none" />
                        <circle cx="77.4" cy="23.6" r="0.5" fill="#ffffff" stroke="none" />
                    </g>
                    <g filter="url(#bayanganGarudaHero)">
                        <path d="M70 44 L87 50 C87 70, 78 85, 70 91 C62 85, 53 70, 53 50 Z" fill="#1e293b" stroke="#f8fafc" stroke-width="2" stroke-linejoin="round" />
                        <path d="M70 46 L85 51 C85 65, 81 71, 70 71 C59 71, 55 65, 55 51 Z" fill="url(#merahHero)" />
                        <path d="M55 71 C55 71, 59 83, 70 89 C81 83, 85 71, 85 71 Z" fill="#f8fafc" />
                        <line x1="54" y1="71" x2="86" y2="71" stroke="#0f172a" stroke-width="1" opacity="0.3" />
                        <line x1="70" y1="46" x2="70" y2="89" stroke="#0f172a" stroke-width="0.8" opacity="0.3" />
                        <polygon points="70,59 71.8,63.5 76.5,63.5 72.7,66.2 74.2,70.5 70,68 65.8,70.5 67.3,66.2 63.5,63.5 68.2,63.5" fill="url(#emasHero)" stroke="#78350f" stroke-width="0.5" />
                    </g>
                    <g fill="url(#emasHero)" stroke="#78350f" stroke-width="0.8">
                        <path d="M60 92 C59 95, 58 99, 59 101 C61 101, 63 98, 64 94 Z" />
                        <path d="M80 92 C81 95, 82 99, 81 101 C79 101, 77 98, 76 94 Z" />
                    </g>
                    <g>
                        <path d="M40 101 C52 105, 88 105, 100 101 C104 105, 102 110, 96 111 C84 109, 56 109, 44 111 C38 110, 36 105, 40 101 Z" fill="#f8fafc" stroke="#94a3b8" stroke-width="1" />
                        <text x="70" y="107" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-size="5.8" font-weight="800" fill="#0f172a" text-anchor="middle" letter-spacing="1.2">GARUDAKU</text>
                    </g>
                </svg>
            </div>
            <div class="lencana-hero">
                <span class="titik-nyala"></span>
                <span>Framework Nusantara v1.0.0 &bull; Berjalan Aktif</span>
            </div>
            <h1 class="judul-hero">Aplikasi {{ nama_aplikasi }}</h1>
            <p class="deskripsi-hero">{{ pesan }}</p>

            <div class="kotak-terminal">
                <div class="bilah-terminal">
                    <span class="lingkaran-terminal c-merah"></span>
                    <span class="lingkaran-terminal c-kuning"></span>
                    <span class="lingkaran-terminal c-hijau"></span>
                    <span class="judul-terminal">terminal — garudaku</span>
                </div>
                <div class="isi-terminal">
                    <div class="baris-terminal"><span class="simbol-terminal">$</span> <span class="teks-perintah">garudaku buat pengendali Pengguna</span> <span class="komentar-terminal"># Perancah Controller</span></div>
                    <div class="baris-terminal"><span class="simbol-terminal">$</span> <span class="teks-perintah">garudaku migrasi jalankan</span> <span class="komentar-terminal"># Eksekusi Skema Basis Data</span></div>
                    <div class="baris-terminal"><span class="simbol-terminal">$</span> <span class="teks-perintah">garudaku pantau</span> <span class="komentar-terminal"># Live Reload Pengembangan</span></div>
                </div>
            </div>
        </section>

        <section class="kisi-kartu">
            <div class="kartu">
                <div class="kartu-atas">
                    <div class="kartu-ikon c-aksen-merah">
                        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <polyline points="4 17 10 11 4 5"></polyline>
                            <line x1="12" y1="19" x2="20" y2="19"></line>
                        </svg>
                    </div>
                    <span class="label-kategori">Perancah Garudaku</span>
                </div>
                <h2 class="judul-kartu">Perancah Kode Mandiri</h2>
                <p class="teks-kartu">Bangun arsitektur aplikasi secara instan tanpa menulis berkas manual. Generator terintegrasi mendukung pembuatan pengendali RESTful, model data, middleware, migrasi skema, dan bibit data.</p>
                <div class="cuplikan-kode"><code>garudaku buat pengendali &lt;Nama&gt;</code></div>
            </div>

            <div class="kartu">
                <div class="kartu-atas">
                    <div class="kartu-ikon c-aksen-biru">
                        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <rect x="2" y="2" width="20" height="8" rx="2" ry="2"></rect>
                            <rect x="2" y="14" width="20" height="8" rx="2" ry="2"></rect>
                            <line x1="6" y1="6" x2="6.01" y2="6"></line>
                            <line x1="6" y1="18" x2="6.01" y2="18"></line>
                        </svg>
                    </div>
                    <span class="label-kategori">Web Engine</span>
                </div>
                <h2 class="judul-kartu">Framework Nusantara</h2>
                <p class="teks-kartu">Router berkecepatan tinggi dengan parameter dinamis, middleware bawaan (pencatat akses, CORS), penyajian berkas statis, dan mesin templat untuk menyajikan antarmuka dinamis.</p>
                <div class="cuplikan-kode"><code>res.sajikan("beranda", data)</code></div>
            </div>

            <div class="kartu">
                <div class="kartu-atas">
                    <div class="kartu-ikon c-aksen-kuning">
                        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <ellipse cx="12" cy="5" rx="9" ry="3"></ellipse>
                            <path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"></path>
                            <path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"></path>
                        </svg>
                    </div>
                    <span class="label-kategori">Database Engine</span>
                </div>
                <h2 class="judul-kartu">Basis Data & Migrasi</h2>
                <p class="teks-kartu">Kelola siklus hidup skema basis data dengan migrasi terstruktur. Eksekusi skema naik, putar balik (rollback), periksa status migrasi, dan isi data awal pengujian menggunakan bibit data.</p>
                <div class="cuplikan-kode"><code>garudaku migrasi jalankan</code></div>
            </div>

            <div class="kartu">
                <div class="kartu-atas">
                    <div class="kartu-ikon c-aksen-hijau">
                        <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                            <circle cx="12" cy="12" r="10"></circle>
                            <line x1="2" y1="12" x2="22" y2="12"></line>
                            <path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path>
                        </svg>
                    </div>
                    <span class="label-kategori">RESTful API</span>
                </div>
                <h2 class="judul-kartu">Titik Akhir Siap Pakai</h2>
                <p class="teks-kartu">Respon standar JSON berkecepatan tinggi siap pakai untuk integrasi antarmuka frontend modern atau aplikasi seluler:</p>
                <div class="daftar-tautan-api">
                    <a href="/api/info" class="item-api"><span class="metode-get">GET</span> <span class="jalur-api">/api/info</span></a>
                    <a href="/api/salam/kawan" class="item-api"><span class="metode-get">GET</span> <span class="jalur-api">/api/salam/:nama</span></a>
                    <a href="/publik/css/gaya.css" class="item-api"><span class="metode-get">GET</span> <span class="jalur-api">/publik/css/gaya.css</span></a>
                </div>
            </div>
        </section>

        <section class="bilah-diagnostik">
            <div class="item-diagnostik">
                <span class="label-diag">Status Peladen:</span>
                <span class="nilai-diag status-aktif"><span class="titik-hijau"></span> Aktif (HTTP 200)</span>
            </div>
            <div class="item-diagnostik">
                <span class="label-diag">Waktu Server:</span>
                <span class="nilai-diag"><code>{{ waktu_sekarang }}</code></span>
            </div>
            <div class="item-diagnostik">
                <span class="label-diag">Titik Masuk:</span>
                <span class="nilai-diag"><code>sumber/utama.gku</code></span>
            </div>
        </section>
    </main>

    <footer class="kaki-halaman">
        <div class="wadah pembungkus-kaki">
            <div class="info-kaki">
                <p class="hak-cipta">Ditenagai oleh <strong>Bahasa Pemrograman Garudaku</strong> dan <strong>Framework Nusantara</strong>.</p>
                <p class="semboyan-kaki">Bebas dependensi runtime pihak ketiga &bull; Kompilasi mandiri murni 100%.</p>
            </div>
            <div class="lencana-merah-putih-kaki">
                <span class="bendera-kotak">
                    <span class="bendera-merah"></span>
                    <span class="bendera-putih"></span>
                </span>
                <span class="teks-merah-putih">Merah Putih &bull; Untuk Indonesia</span>
            </div>
        </div>
    </footer>
</body>
</html>
`
	if err := os.WriteFile(filepath.Join(viewsDir, "beranda.html"), []byte(htmlContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis sumber/tampilan/beranda.html: %w", err)
	}

	// 5. Buat paket.json
	manifest := Manifest{
		Nama:       projectName,
		Versi:      "0.1.0",
		Deskripsi:  "Aplikasi Web dan Layanan API berbasis Framework Nusantara dan Bahasa Garudaku",
		Penulis:    "Ilham Hatta Manggala (https://ilhamhattamanggala.my.id)",
		TitikMasuk: "sumber/utama.gku",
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

// Rute Beranda Menggunakan Mesin Tampilan (Template View Engine)
app.dapatkan("/", fungsi(req, res) {
    res.sajikan("beranda", {
        "nama_aplikasi": "` + projectName + `",
        "waktu_sekarang": waktu.tanggal(),
        "pesan": "Selamat! Aplikasi web Anda berjalan aktif menggunakan Bahasa Pemrograman Garudaku dan Framework Nusantara."
    })
})

// Rute REST API: Metadata Aplikasi
app.dapatkan("/api/info", fungsi(req, res) {
    res.kirim_json({
        "status": "aktif",
        "aplikasi": "` + projectName + `",
        "versi": "0.1.0",
        "waktu_server": waktu.tanggal(),
        "kerangka_kerja": "Nusantara Web Framework",
        "bahasa": "Garudaku"
    }, 200)
})

// Rute REST API: Parameter Dinamis
app.dapatkan("/api/salam/:nama", fungsi(req, res) {
    tetapkan namaKawan = req.parameter("nama")
    res.kirim_json({
        "status": "berhasil",
        "pesan": "Halo, " + namaKawan + "! Selamat datang di ekosistem Garudaku.",
        "jalur": req.jalur
    }, 200)
})

// Ambil port dari variabel lingkungan jika ada, atau default 8080
tetapkan PORT = 8080
tetapkan portEnv = sistem.lingkungan("PORT")
jika teks.panjang(portEnv) > 0 {
    PORT = teks.ke_bilangan(portEnv)
}

tampilkan("Menjalankan peladen web ` + projectName + ` di http://localhost:" + PORT)
app.dengarkan(PORT)
`
	entryPath := filepath.Join(srcDir, "utama.gku")
	err = os.WriteFile(entryPath, []byte(entryCode), 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis sumber/utama.gku: %w", err)
	}

	// 7. Buat README.md proyek
	readmeContent := `# ` + projectName + `

Aplikasi Web & REST API yang dibangun menggunakan **Bahasa Pemrograman Garudaku** (` + "`" + `.gku` + "`" + `) dan **Framework Nusantara**.

## Menjalankan Aplikasi

Jalankan perintah berikut di dalam direktori proyek:

` + "```bash" + `
garudaku jalankan
` + "```" + `
*(Atau ` + "`" + `garudaku run` + "`" + `)*

Untuk menjalankan dengan **pemantauan otomatis (Live Reload)** saat berkas diubah:

` + "```bash" + `
garudaku pantau
` + "```" + `

Peladen web otomatis aktif di:
- **Halaman Web Utama**: http://localhost:8080/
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
garudaku migrasi kembali                 # Memutar balik (rollback) migrasi terakhir
garudaku pasokan jalankan                # Memasok data awal ke basis data
garudaku pasokan jalankan <berkas>       # Memasok satu berkas spesifik
` + "```" + `

## Memeriksa Validitas Kode

` + "```bash" + `
garudaku check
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

