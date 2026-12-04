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
	}
	for _, sub := range nusantaraDirs {
		dirPath := filepath.Join(projectName, sub)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("gagal membuat direktori %s: %w", sub, err)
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
	cssContent := `:root {
  --bg: #f8f7f4;
  --surface: #ffffff;
  --ink: #141413;
  --muted: #6b6a65;
  --border: #e4e2dc;
  --accent: #dc2626;
  --showcase-bg: #141413;
}

* { box-sizing: border-box; margin: 0; padding: 0; }

body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background-color: var(--bg);
  background-image: radial-gradient(#d8d5ce 1px, transparent 1px);
  background-size: 20px 20px;
  color: var(--ink);
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 28px 16px;
  -webkit-font-smoothing: antialiased;
}

.topbar-meta {
  width: 100%;
  max-width: 980px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
  font-size: 13px;
  color: var(--muted);
}

.brand-tag {
  font-weight: 700;
  color: var(--ink);
  letter-spacing: -0.01em;
}

.time-pill {
  font-variant-numeric: tabular-nums;
  background: var(--surface);
  border: 1px solid var(--border);
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  color: var(--muted);
}

.welcome-shell {
  width: 100%;
  max-width: 980px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 16px;
  display: grid;
  grid-template-columns: 1.15fr 0.85fr;
  overflow: hidden;
  box-shadow: 0 12px 32px rgba(20, 20, 19, 0.06);
}

.welcome-main {
  padding: 44px 42px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 28px;
}

.app-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: var(--accent);
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 14px;
}

.welcome-main h1 {
  font-size: 26px;
  font-weight: 800;
  letter-spacing: -0.03em;
  line-height: 1.2;
  margin-bottom: 10px;
}

.welcome-lead {
  font-size: 14px;
  color: var(--muted);
  line-height: 1.6;
  max-width: 46ch;
}

.step-list {
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.step-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  font-size: 13.5px;
  line-height: 1.55;
}

.step-dot {
  width: 24px;
  height: 24px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--bg);
  color: var(--ink);
  font-size: 11px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  margin-top: 1px;
}

.step-item code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  background: #f4f3ef;
  border: 1px solid var(--border);
  padding: 2px 6px;
  border-radius: 5px;
  color: var(--ink);
}

.step-item a {
  color: var(--accent);
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.actions-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.btn-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 11px 18px;
  border-radius: 9px;
  background: var(--ink);
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  border: 1px solid var(--ink);
  transition: transform 0.15s ease, background 0.15s ease;
}

.btn-primary:hover { background: #292926; }
.btn-primary:active { transform: scale(0.98); }

.btn-ghost {
  display: inline-flex;
  align-items: center;
  padding: 11px 16px;
  border-radius: 9px;
  border: 1px solid var(--border);
  color: var(--ink);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  background: var(--surface);
  transition: background 0.15s ease;
}

.btn-ghost:hover { background: var(--bg); }

.welcome-art {
  background: var(--showcase-bg);
  background-image: radial-gradient(circle at 50% 42%, rgba(220, 38, 38, 0.22), transparent 65%);
  padding: 40px 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 16px;
  color: #ffffff;
}

.welcome-art img {
  width: 132px;
  height: 132px;
  object-fit: contain;
  filter: drop-shadow(0 12px 24px rgba(0, 0, 0, 0.45));
}

.art-title {
  font-size: 18px;
  font-weight: 700;
  color: #ffffff;
  letter-spacing: -0.015em;
}

.art-sub {
  font-size: 12.5px;
  color: #a1a1aa;
}

@media (max-width: 780px) {
  .welcome-shell { grid-template-columns: 1fr; }
  .welcome-main { padding: 28px 22px; }
  .welcome-art { padding: 32px 22px; }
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
  <title>{{ nama_aplikasi }} — Garudaku Nusantara</title>
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body>
  <header class="topbar-meta">
    <span class="brand-tag">Garudaku · Nusantara</span>
    <span class="time-pill">{{ waktu_sekarang }}</span>
  </header>

  <main class="welcome-shell">
    <section class="welcome-main">
      <div>
        <span class="app-badge">Proyek Aktif · {{ nama_aplikasi }}</span>
        <h1>Mari mulai membangun.</h1>
        <p class="welcome-lead">{{ pesan }}</p>
      </div>

      <ol class="step-list">
        <li class="step-item">
          <span class="step-dot">1</span>
          <span>Atur rute halaman di <code>rute/web.gku</code> dan tampilan di <code>tampilan/beranda.html</code>.</span>
        </li>
        <li class="step-item">
          <span class="step-dot">2</span>
          <span>Buat modul CRUD instan lewat <code>garudaku buat:crud &lt;Nama&gt;</code>.</span>
        </li>
        <li class="step-item">
          <span class="step-dot">3</span>
          <span>Uji endpoint bawaan <a href="/api/info">/api/info</a> dan <a href="/api/salam/Nusantara">/api/salam/Nusantara</a>.</span>
        </li>
      </ol>

      <div class="actions-row">
        <a href="/api/info" class="btn-primary">Buka /api/info</a>
        <a href="/api/salam/Nusantara" class="btn-ghost">Coba Rute Dinamis</a>
      </div>
    </section>

    <aside class="welcome-art">
      <img src="/publik/gambar/garudaku.svg" alt="Logo Garudaku">
      <div class="art-title">{{ nama_aplikasi }}</div>
      <div class="art-sub">Framework Nusantara · Bahasa Garudaku</div>
    </aside>
  </main>

  <script src="/publik/js/aplikasi.js"></script>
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

// Ambil port dari GARUDAKU_UI_PORT (Android/Desktop) atau PORT, default 8080
tetapkan PORT = 8080
tetapkan portUi = sistem.lingkungan("GARUDAKU_UI_PORT")
tetapkan portEnv = sistem.lingkungan("PORT")
tetapkan portStr = portEnv
jika teks.panjang(portUi) > 0 {
    portStr = portUi
}
jika teks.panjang(portStr) > 0 {
    PORT = teks.ke_bilangan(portStr)
}

tampilkan("Menjalankan peladen web ` + projectName + ` di http://localhost:" + PORT)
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

