<p align="center">
  <img src="garudaku.png" alt="Logo Garudaku" width="160">
</p>

<h1 align="center">GARUDAKU</h1>

<p align="center">
  <strong>Bahasa Pemrograman Mandiri Indonesia &amp; Framework Nusantara</strong><br>
  Sintaks Bahasa Indonesia &bull; Native 64-bit &bull; Mandiri &bull; Zero Dependency
</p>

<p align="center">
  <a href="dist/Garudaku.exe"><img src="https://img.shields.io/badge/Versi-1.0.0-gold.svg?style=for-the-badge" alt="Versi"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Lisensi-MIT-blue.svg?style=for-the-badge" alt="Lisensi"></a>
  <a href="COMMAND.md"><img src="https://img.shields.io/badge/Dokumentasi-COMMAND.md-green.svg?style=for-the-badge" alt="Dokumentasi"></a>
  <a href="#"><img src="https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20Wasm-red.svg?style=for-the-badge" alt="Platform"></a>
</p>

<p align="center">
  <a href="dist/Garudaku.exe">
    <img src="https://img.shields.io/badge/UNDUH%20GARUDAKU%201.0.0-WINDOWS%20(64--BIT)-dc2626?style=for-the-badge&logo=windows&logoColor=white" alt="Unduh Garudaku Windows">
  </a>
</p>

---

## Tentang Garudaku

**Garudaku** adalah bahasa pemrograman mandiri modern yang menggunakan tata bahasa Indonesia sebagai sintaks utamanya. Garudaku dirancang untuk memberikan pengalaman rekayasa perangkat lunak yang ekspresif, cepat, dan independen tanpa ketergantungan pada runtime bahasa lain.

Dilengkapi dengan **Framework Nusantara** (kerangka kerja web resmi Garudaku), bahasa ini memungkinkan pengembang membangun aplikasi desktop native, utilitas baris perintah, layanan REST API, hingga platform aplikasi web fullstack skala produksi secara terpadu.

---

## Paket Unduhan & Instalasi

Pilih paket instalasi resmi Garudaku yang sesuai dengan kebutuhan Anda:

| Paket Distribusi | Platform / Format | Tautan Unduh |
| :--- | :--- | :--- |
| **Pemasang Mandiri Garudaku (One-Click GUI)** | Windows 10/11 (64-bit) | [dist/Garudaku.exe](dist/Garudaku.exe) |
| **Pemasang Skrip Portabel** | Windows CMD / Batch | [dist/Pasang-Garudaku.bat](dist/Pasang-Garudaku.bat) |
| **Ekstensi Resmi Editor** | Visual Studio Code / Antigravity IDE | [dist/garudaku-vscode-1.0.0.vsix](dist/garudaku-vscode-1.0.0.vsix) |

---

## Fitur Utama

- **Sintaks Berbahasa Indonesia**: Menulis kode dengan struktur logika alami dan kosakata baku Indonesia yang mudah dipelajari.
- **Kompilasi Mesin Asli (Native 64-bit)**: Mengompilasi langsung ke biner mesin untuk performa optimal dan waktu mulai instan.
- **Framework Nusantara Terintegrasi**: Ekosistem web lengkap dengan perutean deklaratif, arsitektur MVC, Fluent Active Record, dan mesin tampilan HTML.
- **Pustaka Standar Lengkap (17 Modul Bawaan)**: Modul murni untuk matematika, teks, berkas, waktu, sistem, jaringan, JSON, kriptografi, basis data, SQL, arsip, antarmuka terminal, dan FFI.
- **Perkakas Bawaan Siap Pakai**: Dukungan Language Server Protocol (LSP), REPL interaktif, pemformat kode otomatis, penguji unit terintegrasi, dan audit keamanan mandiri.

---

## Memulai Cepat

Setelah memasang Garudaku, buka terminal Anda (CMD atau PowerShell) dan jalankan dua langkah awal berikut:

### 1. Memeriksa Versi Instalasi
Pastikan kompiler Garudaku telah terpasang dengan baik:
```bash
garudaku version
```
*Keluaran:*
```text
Garudaku version 1.0.0
```

### 2. Membuat Proyek Web Baru
Buat proyek aplikasi web lengkap berbasis Framework Nusantara:
```bash
garudaku proyek baru aplikasi_saya
```

Untuk seluruh daftar perintah lengkap (menjalankan peladen, migrasi basis data, pengujian, cetak biru CRUD, dan kompilasi biner), silakan lihat [COMMAND.md](COMMAND.md).

---

## Contoh Kode Garudaku

### 1. Program Halo Dunia & Struktur Data
```garudaku
// Simpan sebagai salam.gku
gunakan waktu

fungsi salam(nama: Teks) {
    tampilkan("Halo, " + nama + "! Selamat datang di Garudaku.")
    tampilkan("Waktu saat ini: " + waktu.tanggal())
}

salam("Kawan")
```

### 2. Aplikasi Web dengan Framework Nusantara
```garudaku
// Simpan sebagai peladen.gku
gunakan nusantara

tetapkan app = nusantara.buat()

app.dapatkan("/", fungsi(req, res) {
    res.kirim_html("<h1>Selamat Datang di Framework Nusantara!</h1>", 200)
})

app.dapatkan("/api/info", fungsi(req, res) {
    res.kirim_json({
        "bahasa": "Garudaku",
        "kerangka": "Framework Nusantara",
        "status": "aktif"
    }, 200)
})

app.dengarkan(8080)
```

---

## Navigasi Dokumentasi Repositori

- [COMMAND.md](COMMAND.md) — Panduan lengkap dan referensi seluruh perintah CLI Garudaku.
- [SUPPORT.md](SUPPORT.md) — Saluran bantuan teknis, pusat dukungan, dan pelaporan isu.
- [SECURITY.md](SECURITY.md) — Kebijakan keamanan, pelaporan celah, dan fitur audit keamanan.
- [CONTRIBUTING.md](CONTRIBUTING.md) — Panduan kontribusi bagi pengembang komunitas.
- [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) — Pedoman perilaku dan etika komunitas.
- [LICENSE](LICENSE) — Lisensi perangkat lunak terbuka (MIT License).
- [docs/spesifikasi-bahasa.md](docs/spesifikasi-bahasa.md) — Spesifikasi teknis formal tata bahasa Garudaku.

---

## Pengembang & Penulis

Proyek Bahasa Pemrograman Garudaku dan Framework Nusantara diinisiasi dan dikembangkan oleh:

- **Pengembang Utama**: **Ilham Hatta Manggala**
- **Portofolio Resmi**: [ilhamhattamanggala.my.id](https://ilhamhattamanggala.my.id)

---

## Komunitas & Kontribusi

Garudaku dikembangkan dengan semangat kemandirian teknologi nasional dan gotong royong terbuka. Seluruh kontribusi perbaikan kode, penambahan pustaka, maupun dokumentasi sangat kami apresiasi. Silakan baca [CONTRIBUTING.md](CONTRIBUTING.md) untuk memulai.

---

## Lisensi

Proyek Garudaku dilisensikan di bawah naungan [MIT License](LICENSE).
