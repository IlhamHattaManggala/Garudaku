# Garudaku Language Support

Dukungan perkakas resmi untuk **Bahasa Pemrograman Garudaku (.gku)** pada VS Code, Antigravity IDE, Cursor, dan lingkungan editor modern.

---

## Gambaran Umum

Ekstensi ini menyediakan lingkungan pengembangan lengkap dan terintegrasi untuk menulis, memeriksa, dan menjalankan kode sumber bahasa pemrograman Garudaku secara cepat, nyaman, dan presisi.

---

## Fitur Utama

### 1. Pewarnaan Sintaks Presisi Tinggi (TextMate Grammar)
- Pewarnaan lengkap untuk semua kata kunci inti bahasa Garudaku:
  - Deklarasi & Kendali Alur: `fungsi`, `kembalikan`, `jika`, `kalau`, `lainnya`, `selama`, `untuk`, `pilih`, `kasus`, `bawaan`
  - Struktur Berorientasi Objek: `kelas`, `metode`, `sifat`, `baru`, `ini`
  - Penanganan Kesalahan: `coba`, `tangkap`, `akhirnya`, `lempar`
  - Modul & Paket: `gunakan`, `impor`, `ekspor`, `dari`
  - Variabel & Konstanta: `tetapkan`, `konstan`, `benar`, `salah`, `kosong`
- Penyorotan string, interpolasi templat, angka desimal, heksadesimal, biner, dan operator logika/aritmatika.
- Dukungan komentar tunggal (`#` dan `//`) serta blok komentar (`/* ... */`).

### 2. Cuplikan Kode Cerdas (Intellisense Snippets)
Mempercepat penulisan kode dengan cuplikan otomatis:
- `fungsi` - Pembuatan fungsi baru dengan parameter dan blok isi
- `jika` - Struktur percabangan logika
- `jika-lainnya` - Percabangan lengkap dengan kondisi alternatif
- `selama` - Perulangan dengan kondisi logika
- `untuk` - Perulangan terhitung berbasis rentang atau koleksi
- `kelas` - Struktur kelas mandiri dengan konstruktor dan metode
- `cetak` - Perintah pencetakan ke terminal standar
- `coba-tangkap` - Penanganan eksepsi terstruktur

### 3. Konfigurasi Bahasa & Struktur Kode
- Penutupan pasangan tanda kurung otomatis: `{ }`, `[ ]`, `( )`, `" "`, `' '`.
- Pengaturan indentasi otomatis saat menekan tombol Enter setelah blok pembuka.
- Pintasan peralihan komentar baris dan komentar blok secara instan.

### 4. Perintah Terintegrasi (Command Palette)
- `Garudaku: Jalankan Berkas (.gku)` - Mengeksekusi berkas kode saat ini melalui terminal kompilator.
- `Garudaku: Periksa Sintaks & Tipe` - Melakukan verifikasi diagnostik semantik dan keamanan kode tanpa menjalankan biner.
- `Garudaku: Format Berkas Kode` - Merapikan struktur indentasi dan spasi kode secara otomatis.

---

## Pengaturan Ekstensi (Configuration)

Anda dapat menyesuaikan pengaturan ekstensi melalui *Settings* editor:

- `garudaku.executablePath`: Jalur absolut menuju biner `garudaku.exe` (bawaan: mencari otomatis dari variabel lingkungan PATH).
- `garudaku.format.enable`: Mengaktifkan pemformatan kode otomatis saat berkas disimpan.
- `garudaku.lint.enable`: Mengaktifkan pemeriksaan diagnostik dan analisis galat semantik secara langsung.

---

## Ekosistem

Bahasa Pemrograman Garudaku didesain secara mandiri untuk menghadirkan kedaulatan komputasi dengan performa tinggi dan 100% bebas dependensi eksternal.

