# PANDUAN LENGKAP PERINTAH CLI GARUDAKU

Dokumentasi resmi seluruh perintah antarmuka baris perintah (*Command Line Interface* / CLI) untuk **Bahasa Pemrograman Garudaku** dan **Framework Nusantara**.

---

## Daftar Isi
1. [Sintaks Umum](#1-sintaks-umum)
2. [Informasi, Versi & Bantuan](#2-informasi-versi--bantuan)
3. [Manajemen Proyek & Paket](#3-manajemen-proyek--paket)
4. [Kompilasi & Eksekusi Program](#4-kompilasi--eksekusi-program)
5. [Pengembangan Web & Framework Nusantara](#5-pengembangan-web--framework-nusantara)
6. [Cetak Biru Perancah (Scaffolding)](#6-cetak-biru-perancah-scaffolding)
7. [Manajemen Basis Data & Migrasi](#7-manajemen-basis-data--migrasi)
8. [Pemeriksaan Kualitas, Pemformatan & Pengujian](#8-pemeriksaan-kualitas-pemformatan--pengujian)
9. [Diagnostik Tingkat Rendah Compiler](#9-diagnostik-tingkat-rendah-compiler)
10. [Variabel Lingkungan (Environment Variables)](#10-variabel-lingkungan-environment-variables)

---

## 1. Sintaks Umum

```bash
garudaku <perintah> [argumen...] [opsi...]
```

Ekstensi resmi berkas kode sumber Garudaku adalah `.gku`.

---

## 2. Informasi, Versi & Bantuan

### `garudaku version`
Menampilkan versi resmi Garudaku yang terpasang di sistem.

```bash
garudaku version
garudaku -v
garudaku --version
```
**Contoh Keluaran:**
```text
Garudaku version 1.0.0
```
*(Jika ada pembaruan otomatis yang siap diinstal, terminal otomatis menampilkan `Garudaku version 1.0.0 (update ready)`).*

### `garudaku help`
Menampilkan ringkasan seluruh perintah bawaan Garudaku beserta bendera merah-putih terminal.

```bash
garudaku help
garudaku --help
```

### `garudaku info`
Menampilkan rincian lingkungan sistem, arsitektur CPU host, path biner compiler aktif, target kompilasi mesin yang didukung, serta daftar pustaka standar bawaan.

```bash
garudaku info
```

---

## 3. Manajemen Proyek & Paket

### `garudaku proyek baru <nama_proyek>`
Membuat struktur proyek aplikasi web dan REST API baru yang lengkap berbasis Framework Nusantara.

```bash
garudaku proyek baru toko_online
```
**Struktur Folder yang Otomatis Dibuat:**
```text
toko_online/
├── .env                  # Konfigurasi lingkungan (PORT, BASIS_DATA, KUNCI_APLIKASI)
├── .env.contoh           # Templat konfigurasi
├── paket.json            # Manifest proyek dan dependensi pustaka
├── README.md             # Panduan proyek
├── publik/               # Aset statis terbuka
│   ├── css/gaya.css      # Lembar gaya CSS bawaan
│   ├── js/aplikasi.js    # Skrip klien bawaan
│   └── gambar/garuda.svg # Lambang SVG resmi
└── sumber/               # Kode sumber arsitektur Nusantara
    ├── model/            # Entitas data (Model Active Record)
    ├── kendali/          # Pengendali alur bisnis MVC (Controller)
    ├── pasokan/          # Pembenih data awal (Seeder)
    ├── layanan/          # Logika proses bisnis independen (Service)
    ├── gerbang/          # Penyaring akses dan otorisasi (Middleware)
    ├── migrasi/          # Skema tabel basis data berstempel waktu
    ├── rute/             # Pendaftaran endpoint (web.gku & api.gku)
    ├── sumber/           # Sumber daya data transfer (Resources)
    ├── tampilan/         # Templat HTML (Views)
    └── utama.gku         # Titik masuk utama aplikasi peladen
```

### `garudaku paket tambah <nama_paket>`
Menambahkan dependensi pustaka ke dalam `paket.json`.

```bash
garudaku paket tambah autentikasi
```

### `garudaku paket pasang`
Mengunduh dan memasang seluruh dependensi yang terdaftar di berkas `paket.json`.

```bash
garudaku paket pasang
```

### `garudaku paket perbarui`
Memperbarui seluruh pustaka dependensi proyek ke versi terbaru yang kompatibel.

```bash
garudaku paket perbarui
```

---

## 4. Kompilasi & Eksekusi Program

### `garudaku jalankan <berkas.gku>` / `garudaku run`
Mengeksekusi program Garudaku secara langsung melalui mesin evaluasi bytecode mandiri berkecepatan tinggi, termasuk mode lintas platform Desktop dan Android.

```bash
garudaku jalankan sumber/utama.gku
garudaku run program.gku

# Jalankan langsung sebagai jendela Desktop native (WebView2)
garudaku run sumber/utama.gku --desktop

# Build APK dan langsung jalankan di perangkat/emulator Android via ADB
garudaku run sumber/utama.gku --android
```

### `garudaku build <berkas.gku> [opsi]`
Mengompilasi berkas Garudaku menjadi berkas biner eksekusi mesin (*native binary executable*), bundle Web/PWA, maupun berkas `.apk` Android mandiri.

```bash
# Kompilasi native Windows (.exe) atau target Desktop aktif
garudaku build sumber/utama.gku --target windows -o dist/aplikasi.exe
garudaku build sumber/utama.gku --target=desktop

# Kompilasi native Linux ELF64 (AArch64 / x86-64)
garudaku build sumber/utama.gku --target linux -o dist/aplikasi_linux

# Kompilasi Android APK tertanda (otomatis membundel proyek Nusantara & runtime ARM64)
garudaku build sumber/utama.gku --target=android

# Kompilasi Web / PWA (Wasm + HTML + manifest.json)
garudaku build sumber/utama.gku --target=web

# Tingkat optimasi kompilasi (-O0, -O1, -O2, -O3)
garudaku build sumber/utama.gku -O2 -o dist/aplikasi_cepat.exe
```

### `garudaku wasm <berkas.gku> [opsi]`
Mengompilasi program Garudaku menjadi berkas biner WebAssembly (`.wasm`) lengkap dengan berkas HTML runner untuk dijalankan langsung di peramban web modern.

```bash
garudaku wasm sumber/animasi.gku -o dist/animasi.wasm
```

### `garudaku repl`
Membuka lingkungan interaktif baris perintah REPL (*Read-Eval-Print Loop*) Garudaku.

```bash
garudaku repl
```
Ketik `keluar` atau tekan `CTRL+C` untuk menutup REPL.

---

## 5. Pengembangan Web & Framework Nusantara

### `garudaku run` / `garudaku jalankan`
Menjalankan peladen HTTP Framework Nusantara pada port yang ditentukan (default `8080`), atau langsung sebagai aplikasi Desktop dan Android dari satu proyek yang sama.

```bash
garudaku run
garudaku jalankan
garudaku run --desktop
garudaku run --android
```

### `garudaku pantau` / `garudaku run --pantau`
Menjalankan peladen dengan fitur *Live Reload* / *Hot Reloading*. Setiap ada berkas `.gku` atau template `.html` yang diubah dan disimpan, peladen akan memuat ulang secara otomatis tanpa perlu restart manual.

```bash
garudaku pantau
garudaku run --pantau
garudaku run -w
```

### `garudaku rute [target]`
Memindai berkas sumber aplikasi dan menampilkan tabel seluruh rute HTTP yang terdaftar secara rapi di terminal.

```bash
garudaku rute
garudaku rute sumber/utama.gku
```
**Contoh Keluaran:**
```text
================================================================================
GARUDAKU INSPEKSI RUTE APLIKASI (FRAMEWORK NUSANTARA)
================================================================================
+--------+----------------------+---------------------------+
| METODE | POLA RUTE            | LOKASI DEFINISI           |
+--------+----------------------+---------------------------+
| GET    | /                    | sumber\utama.gku:28       |
| GET    | /produk              | sumber\utama.gku:34       |
| GET    | /produk/tambah       | sumber\utama.gku:34       |
| POST   | /produk              | sumber\utama.gku:34       |
| GET    | /produk/:id          | sumber\utama.gku:34       |
| GET    | /produk/:id/ubah     | sumber\utama.gku:34       |
| PUT    | /produk/:id          | sumber\utama.gku:34       |
| DELETE | /produk/:id          | sumber\utama.gku:34       |
| GET    | /api/info            | sumber\utama.gku:49       |
+--------+----------------------+---------------------------+
Total: 9 rute terdaftar.
```

---

## 6. Cetak Biru Perancah (Scaffolding)

Garudaku menyediakan generator cerdas untuk mempercepat pembangunan arsitektur aplikasi MVC:

### `garudaku buat:crud <nama>`
Membuat satu paket perancah CRUD lengkap sekaligus dalam satu perintah:
1. **Model** (`sumber/model/<nama>.gku`)
2. **Kendali** (`sumber/kendali/<nama>_kendali.gku`)
3. **Migrasi** (`sumber/migrasi/<timestamp>_buat_tabel_<nama>.gku`)
4. **Pasokan Data** (`sumber/pasokan/<nama>_pasokan.gku`)
5. **Tampilan Indeks** (`sumber/tampilan/<nama>/indeks.html`)
6. **Tampilan Formulir** (`sumber/tampilan/<nama>/formulir.html`)

```bash
garudaku buat:crud produk
garudaku buat:crud pelanggan
garudaku buat:crud transaksi
```

### `garudaku buat:model <nama>`
Membuat berkas model pemetaan entitas data dengan metode Fluent Active Record (`semua`, `cari`, `buat`, `perbarui`, `hapus`).

```bash
garudaku buat:model Produk
```
*Berkas dibuat di: `sumber/model/produk.gku`*

### `garudaku buat:kendali <nama>`
Membuat berkas kendali (*Controller*) alur bisnis MVC yang mengelola permintaan HTTP.

```bash
garudaku buat:kendali Produk
```
*Berkas dibuat di: `sumber/kendali/produk_kendali.gku`*

### `garudaku buat:migrasi <nama>`
Membuat berkas skema perubahan tabel basis data berstempel waktu ISO.

```bash
garudaku buat:migrasi buat_tabel_produk
```
*Berkas dibuat di: `sumber/migrasi/YYYYMMDDHHMMSS_buat_tabel_produk.gku`*

### `garudaku buat:pasokan <nama>`
Membuat berkas pemasok data awal (*Seeder*) untuk mengisi basis data saat pengujian.

```bash
garudaku buat:pasokan produk
```
*Berkas dibuat di: `sumber/pasokan/produk_pasokan.gku`*

### `garudaku buat:layanan <nama>`
Membuat berkas logika bisnis murni (*Service Layer*) yang terisolasi dari lapisan presentasi web.

```bash
garudaku buat:layanan Pembayaran
```
*Berkas dibuat di: `sumber/layanan/pembayaran.gku`*

### `garudaku buat:gerbang <nama>`
Membuat berkas penyaring akses (*Middleware*) untuk autentikasi, otorisasi, pencatatan log, atau pembatasan kuota request.

```bash
garudaku buat:gerbang Otentikasi
```
*Berkas dibuat di: `sumber/gerbang/otentikasi.gku`*

### `garudaku buat:docker [nama_layanan]`
Menghasilkan `Dockerfile`, `docker-compose.yml`, dan `.dockerignore` siap pakai untuk menjalankan aplikasi Garudaku & Framework Nusantara di dalam kontainer Docker. Berkas-berkas ini juga dibuat secara otomatis saat menjalankan `garudaku proyek baru <nama>`.

```bash
garudaku buat:docker
docker compose up --build
```

---

## 7. Manajemen Basis Data & Migrasi

### `garudaku migrasi status`
Menampilkan tabel status seluruh berkas migrasi (apakah sudah diterapkan atau masih tertunda).

```bash
garudaku migrasi status
garudaku migrasi status -db produksi.db
```

### `garudaku migrasi jalankan [opsi]`
Mengeksekusi seluruh migrasi yang belum diterapkan ke basis data SQLite.

```bash
# Menjalankan seluruh migrasi tertunda
garudaku migrasi jalankan

# Menjalankan satu berkas migrasi tertentu
garudaku migrasi jalankan 20261123202351_buat_tabel_produk.gku

# Menjalankan migrasi sekaligus memasok data awal (seeder)
garudaku migrasi jalankan --pasokan
```

### `garudaku migrasi kembali`
Memutar balik (*rollback*) kumpulan berkas migrasi yang terakhir kali dieksekusi.

```bash
garudaku migrasi kembali
```

### `garudaku pasokan jalankan [opsi]`
Mengeksekusi berkas pasokan data awal ke basis data.

```bash
# Menjalankan seluruh berkas pasokan di sumber/pasokan/
garudaku pasokan jalankan

# Menjalankan satu berkas pasokan spesifik
garudaku pasokan jalankan produk_pasokan.gku
```

---

## 8. Pemeriksaan Kualitas, Pemformatan & Pengujian

### `garudaku check [berkas.gku]`
Memeriksa integritas kode, sintaksis, dan validitas semantik secara menyeluruh tanpa menjalankannya.

```bash
garudaku check sumber/utama.gku
```

### `garudaku fmt <berkas.gku> [-w]`
Memformat kode sumber Garudaku sesuai standar gaya penulisan resmi (*canonical style*).

```bash
# Menampilkan hasil format ke layar
garudaku fmt program.gku

# Menimpa berkas langsung (-w / write in place)
garudaku fmt program.gku -w
```

### `garudaku linter <berkas.gku>`
Menganalisis kode sumber untuk mendeteksi potensi *bug*, variabel yang tidak terpakai, dan pelanggaran standar penulisan.

```bash
garudaku linter sumber/utama.gku
```

### `garudaku uji [target]`
Menjalankan pengujian otomatis (*Unit Test Runner*) bawaan Garudaku.

```bash
# Menjalankan seluruh berkas uji di folder tests/
garudaku uji tests

# Menjalankan satu berkas uji spesifik
garudaku uji tests/matematika_uji.gku
```

### `garudaku audit [target]`
Memindai kode sumber untuk mendeteksi celah keamanan (injeksi SQL, kebocoran token rahasia, eksekusi perintah berbahaya, dll).

```bash
garudaku audit sumber/
```

### `garudaku bench <berkas.gku> [iterasi]`
Melakukan pengukuran performa (*benchmark* kecepatan eksekusi dan alokasi memori) terhadap suatu berkas program.

```bash
garudaku bench contoh/algoritma.gku 1000
```

---

## 9. Diagnostik Tingkat Rendah Compiler

Perintah untuk pengembang compiler, peneliti bahasa, atau diagnostik internal:

### `garudaku tokens <berkas.gku>`
Memindai berkas dan menampilkan urutan leksikal token (baris, kolom, tipe, nilai literal).

```bash
garudaku tokens program.gku
```

### `garudaku ast <berkas.gku>`
Mencetak pohon sintaksis abstrak (*Abstract Syntax Tree*) dari struktur kode sumber.

```bash
garudaku ast program.gku
```

### `garudaku ir <berkas.gku>`
Menampilkan representasi perantara tingkat menengah (*Three-Address Code Intermediate Representation*).

```bash
garudaku ir program.gku
```

### `garudaku docgen <target> [-o folder]`
Mengekstrak komentar dokumentasi otomatis dan menghasilkan dokumen referensi HTML/Markdown.

```bash
garudaku docgen pustaka/ -o dokumentasi_api
```

---

## 10. Variabel Lingkungan (Environment Variables)

| Variabel Lingkungan | Nilai Default | Penjelasan |
| :--- | :--- | :--- |
| `GARUDAKU_HOME` | Otomatis | Jalur folder instalasi utama Garudaku |
| `PORT` | `8080` | Port default peladen HTTP Framework Nusantara |
| `LINGKUNGAN` | `pengembangan` | Mode lingkungan (`pengembangan` atau `produksi`) |
| `BASIS_DATA` | `aplikasi.db` | Nama/jalur berkas basis data SQLite yang digunakan |
| `GARUDAKU_UPDATE_READY` | `0` | Penanda ketersediaan paket pembaruan biner |

---

*Dokumentasi ini mencakup fungsionalitas resmi Garudaku versi 1.0.0. Untuk informasi spesifikasi formal tata bahasa, lihat [docs/spesifikasi-bahasa.md](docs/spesifikasi-bahasa.md).*

