# KEBIJAKAN KEAMANAN (SECURITY POLICY)

Proyek Bahasa Pemrograman Garudaku dan Framework Nusantara berkomitmen menjaga keamanan dan integritas kode bagi seluruh pengembang dan pengguna.

---

## 1. Versi yang Didukung (Supported Versions)

Pembaruan keamanan aktif hanya diberikan pada versi stabil utama berikut:

| Versi | Status Pembaruan Keamanan |
| :--- | :--- |
| **1.0.x** | Didukung Penuh (Rilis Stabil Saat Ini) |
| < 1.0.0 | Tidak Didukung Lagi |

---

## 2. Melaporkan Kerentanan (Reporting a Vulnerability)

Jika Anda menemukan potensi celah keamanan atau kerentanan dalam compiler Garudaku, pustaka standar, atau Framework Nusantara:

1. **Jangan publikasikan kerentanan secara terbuka** melalui GitHub Public Issues, media sosial, atau forum umum.
2. Laporkan secara privat kepada pengembang melalui portofolio resmi:  
   **[https://ilhamhattamanggala.my.id](https://ilhamhattamanggala.my.id)**
3. Dalam laporan Anda, mohon sertakan:
   - Deskripsi singkat mengenai jenis kerentanan (misal: *Buffer Overflow*, *SQL Injection bypass*, *Memory Leak*, atau *Arbitrary Code Execution*).
   - Langkah-langkah reproduksi masalah (*Proof of Concept* atau berkas contoh `.gku`).
   - Versi Garudaku dan sistem operasi yang digunakan.
4. Tim kami akan merespons konfirmasi penerimaan laporan dalam kurun waktu 2 x 24 jam dan memberikan jadwal perbaikan berkala.

---

## 3. Fitur Keamanan Bawaan Compiler Garudaku

Garudaku dirancang dengan mengutamakan prinsip keamanan tingkat tinggi (*secure by default*):

- **Audit Keamanan Terintegrasi (`garudaku audit`)**:  
  Penganalisis statis bawaan memindai kode sumber untuk mendeteksi:
  - Celah injeksi SQL pada kueri basis data.
  - Penggunaan kredensial atau kunci rahasia yang tertulis langsung (*hardcoded secrets*).
  - Eksekusi perintah sistem yang tidak tervalidasi.
  - Sanitasi masukan pengguna yang terlewat.
- **Pemeriksaan Semantik Ketat**:  
  Mendeteksi variabel tanpa inisialisasi, referensi ke luar cakupan (*out-of-scope*), dan inkonsistensi tipe data sebelum kode sempat dikompilasi ke biner mesin.
- **Proteksi Framework Nusantara**:  
  Mendukung sanitasi otomatis formulir masukan, proteksi header HTTP modern, dukungan CORS terkonfigurasi, dan isolasi variabel lingkungan via `.env`.

