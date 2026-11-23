# Spesifikasi Bahasa Pemrograman Garudaku

- **Versi Dokumen:** 1.0.0-draft
- **Status:** Milestone 1 — Spesifikasi Fondasi
- **Ekstensi Berkas:** `.gku`
- **Paradigma:** Multi-paradigma (Imperatif, Prosedural, Berorientasi Objek terstruktur)
- **Model Tipe:** Statis dengan Inferensi Tipe (*Statically Typed with Type Inference*)

---

## 1. Tata Bahasa Leksikal (Lexical Structure)

### 1.1 Encoding dan Karakter
Berkas sumber Garudaku harus dikodekan menggunakan format **UTF-8**. Bahasa bersifat **case-sensitive** (membedakan huruf besar dan kecil).

### 1.2 Spasi dan Pemisah Baris (Whitespace)
Karakter spasi (` `), tab (`\t`), carriage return (`\r`), dan baris baru (`\n`) dianggap sebagai *whitespace*.
- Garudaku mendukung pemisah pernyataan implisit melalui baris baru (`\n`) dan pemisah eksplisit menggunakan titik koma (`;`).
- Titik koma bersifat opsional di akhir baris pernyataan.

### 1.3 Komentar (Comments)
Garudaku mendukung dua bentuk komentar:
1. **Komentar Satu Baris:** Diawali dengan `//` hingga akhir baris.
   ```garudaku
   // Ini adalah komentar satu baris
   ```
2. **Komentar Banyak Baris:** Diawali dengan `/*` dan diakhiri dengan `*/`. Komentar banyak baris dapat bersarang (*nested comments*).
   ```garudaku
   /*
      Komentar multi-baris
      /* bersarang */
   */
   ```

### 1.4 Kata Kunci Resmi (Reserved Keywords)

| Kategori | Kata Kunci | Keterangan |
|---|---|---|
| Deklarasi Variabel | `tetapkan` | Mendeklarasikan variabel yang nilainya dapat diubah (*mutable*) |
| Deklarasi Konstanta | `konstan` | Mendeklarasikan nilai tetap (*immutable*) |
| Percabangan | `jika` | Blok percabangan bersyarat utama |
| Percabangan Alternatif | `atau_jika` | Cabang bersyarat berikutnya |
| Percabangan Akhir | `selain` | Cabang default jika seluruh kondisi sebelumnya salah |
| Perulangan Iterasi | `untuk` | Perulangan pencacah atau perulangan koleksi |
| Perulangan Kondisional | `selama` | Perulangan berbasis kondisi kebenaran (*while*) |
| Kontrol Alur | `berhenti` | Menghentikan paksa perulangan (*break*) |
| Kontrol Alur | `lanjutkan` | Melompati iterasi berjalan (*continue*) |
| Deklarasi Fungsi | `fungsi` | Mendefinisikan fungsi atau prosedur |
| Nilai Kembalian | `kembalikan` | Mengembalikan nilai dari fungsi (*return*) |
| Struktur Data / Objek | `kelas` | Mendeklarasikan tipe bentukan (*class/struct*) |
| Konstruktor | `bangun` | Metode inisialisasi instansi kelas |
| Modularitas | `gunakan` | Mengimpor modul atau pustaka eksternal |
| Penanganan Galat | `coba` | Memulai blok perlindungan eksepsi (*try*) |
| Penanganan Galat | `tangkap` | Menangkap eksepsi kesalahan (*catch*) |
| Penanganan Galat | `akhirnya` | Blok yang selalu dieksekusi di akhir (*finally*) |
| Penanganan Galat | `lempar` | Melempar eksepsi kesalahan (*throw*) |
| Pembersihan Sumber Daya | `tunda` | Menunda eksekusi ekspresi hingga fungsi selesai (*defer*, LIFO) |
| Tipe Pilihan / Enum | `pilihan` | Mendeklarasikan enumerasi nilai terdefinisi (*enum*) |
| Pencocokan Pola | `cocokkan` | Struktur pencocokan pola nilai (*pattern matching*) |
| Kasus Pola | `dengan` | Cabang kasus dalam pencocokan pola (*match case*) |
| Konkurensi | `jalankan` | Menjalankan panggilan fungsi secara asinkron di latar (*spawn/go*) |
| Literal Logika | `benar` | Boolean `true` |
| Literal Logika | `salah` | Boolean `false` |
| Literal Kosong | `kosong` | Representasi ketiadaan nilai (*null/nil/none*) |
| Fungsi Bawaan Dasar | `tampilkan` | Mencetak teks ke standar output (*stdout*) dengan baris baru |

### 1.5 Pengenal (Identifiers)
Pengenal digunakan untuk menamai variabel, fungsi, tipe data, dan konstanta:
- Harus diawali dengan huruf alfabet Latin (`a`-`z`, `A`-`Z`) atau garis bawah (`_`).
- Karakter berikutnya dapat berupa huruf, angka (`0`-`9`), atau garis bawah (`_`).
- Pengenal tidak boleh sama dengan kata kunci resmi yang dicadangkan.

### 1.6 Literal (Literals)
1. **Bilangan Bulat (`Bilangan`):**
   - Desimal: `0`, `42`, `1000`
   - Heksadesimal: `0x2A`, `0xFF`
   - Biner: `0b101010`
   - Pemisah digit menggunakan `_` didukung untuk keterbacaan: `1_000_000`
2. **Bilangan Pecahan (`Desimal`):**
   - `3.14`, `0.5`, `100.0`, `1.2e-3`
3. **Teks (`Teks`):**
   - Literal string tunggal diapit kutip ganda (`"`): `"Halo Indonesia"`
   - Literal string multi-baris diapit tiga kutip ganda (`"""`):
     ```garudaku
     tetapkan kueri = """SELECT id, nama
     FROM pengguna
     WHERE aktif = 1"""
     ```
   - Karakter escape yang didukung: `\n` (baris baru), `\t` (tab), `\"` (kutip), `\\` (garis miring terbalik), `\0` (null byte).
4. **Karakter (`Karakter`):**
   - Diapit tanda kutip tunggal (`'`): `'a'`, `'B'`, `'\n'`
5. **Logika (`Logika`):**
   - Bernilai `benar` atau `salah`.
6. **Kosong (`Kosong`):**
   - Bernilai `kosong`.

---

## 2. Sistem Tipe Data (Type System)

Garudaku menggunakan sistem tipe data statis dengan dukungan inferensi tipe.

### 2.1 Tipe Primitif
* `Bilangan`: Integer 64-bit bertanda tangan (*signed 64-bit integer*).
* `Desimal`: Floating point 64-bit (*IEEE 754 double-precision*).
* `Teks`: Urutan karakter UTF-8 yang immutable dengan alokasi heap otomatis.
* `Karakter`: Karakter Unicode (Rune 32-bit).
* `Logika`: Tipe boolean (`benar` / `salah`).
* `Kosong`: Tipe ketiadaan nilai (*unit/void/null*).

### 2.2 Tipe Majemuk
* `Daftar<T>`: Urutan elemen homogen dinamis (contoh: `Daftar<Bilangan>`).
* `Peta<K, V>`: Struktur data pasangan kunci-nilai (contoh: `Peta<Teks, Bilangan>`).
* `T?`: Tipe opsional (*nullable type*), menandakan bahwa nilai dapat berupa `T` atau `kosong`.

### 2.3 Inferensi Tipe
Jika tipe data tidak ditulis secara eksplisit, compiler wajib menyimpulkan tipenya dari ekspresi inisialisasi:
```garudaku
tetapkan x = 100            // Tipe: Bilangan
tetapkan pesan = "Garudaku"  // Tipe: Teks
tetapkan aktif = benar      // Tipe: Logika
```

Deklarasi eksplisit:
```garudaku
tetapkan x: Bilangan = 100
konstan PI: Desimal = 3.1415926535
```

---

## 3. Operator dan Tingkat Presedensi

Urutan evaluasi ekspresi diatur berdasarkan presedensi dari tertinggi ke terendah:

| Presedensi | Operator | Deskripsi | Asosiatif |
|---|---|---|---|
| 1 (Tertinggi) | `.` `?.` `()` `[]` | Pengaksesan anggota, navigasi aman (*safe navigation*), pemanggilan fungsi, pengindeksan | Kiri ke Kanan |
| 2 | `!` `-` (uner) `+` (uner) | Notasi logika, negasi aritmatika | Kanan ke Kiri |
| 3 | `*` `/` `%` | Perkalian, pembagian, sisa bagi | Kiri ke Kanan |
| 4 | `+` `-` | Penjumlahan, pengurangan, konkatenasi teks | Kiri ke Kanan |
| 5 | `<` `<=` `>` `>=` | Pembanding relasional | Kiri ke Kanan |
| 6 | `==` `!=` | Kesetaraan nilai | Kiri ke Kanan |
| 7 | `&&` | Konjungsi logika (*dan*) | Kiri ke Kanan |
| 8 | `\|\|` | Disjungsi logika (*atau*) | Kiri ke Kanan |
| 9 | `??` | *Null coalescing operator* (pemberian nilai bawaan jika kiri kosong) | Kanan ke Kiri |
| 10 (Terendah) | `=` `+=` `-=` `*=` `/=` | Penugasan (*assignment*) | Kanan ke Kiri |

---

## 4. Struktur Kontrol Alur

### 4.1 Percabangan (`jika`, `atau_jika`, `selain`)
```garudaku
jika nilai >= 85 {
    tampilkan("Nilai A")
} atau_jika nilai >= 70 {
    tampilkan("Nilai B")
} selain {
    tampilkan("Nilai C")
}
```

### 4.2 Perulangan Bersyarat (`selama`)
```garudaku
tetapkan i = 0
selama i < 5 {
    tampilkan(i)
    i = i + 1
}
```

### 4.3 Perulangan Rentang / Koleksi (`untuk`)
```garudaku
// Perulangan rentang
untuk i di 1..5 {
    tampilkan(i)
}
```

### 4.4 Penghentian dan Pelanjutan
* `berhenti`: Keluar seketika dari perulangan terdekat.
* `lanjutkan`: Langsung melangkah ke evaluasi siklus iterasi berikutnya.

---

## 5. Fungsi dan Prosedur

Fungsi dideklarasikan dengan kata kunci `fungsi`:
```garudaku
fungsi tambah(a: Bilangan, b: Bilangan): Bilangan {
    kembalikan a + b
}

// Prosedur tanpa nilai kembalian (opsional: Kosong)
fungsi sapa(nama: Teks) {
    tampilkan("Halo, " + nama)
}
```

---

## 6. Cakupan dan Manajemen Memori (Scope & Lifetime)

1. **Blok Leksikal `{ }`**: Setiap variabel yang dideklarasikan di dalam blok hanya dapat diakses dalam cakupan blok tersebut atau blok di dalamnya (*nested scope*).
2. **Variable Shadowing**: Deklarasi variabel dengan nama yang sama di dalam cakupan anak diperbolehkan dan akan menutupi variabel cakupan induk untuk durasi blok anak tersebut.
3. **Memori Primitif vs Majemuk**:
   - Primitif (`Bilangan`, `Desimal`, `Logika`, `Karakter`) dialokasikan pada stack/register mesin.
   - Majemuk (`Teks`, `Daftar`, `Peta`, objek `kelas`) dialokasikan pada heap dengan pelacakan referensi/alokator runtime Garudaku.

---

## 7. Pustaka Standar Resmi (Official Standard Library Modules)

Garudaku menyertakan 17 modul pustaka standar bawaan tanpa dependensi eksternal:

| Modul | Deskripsi Singkat |
|---|---|
| `matematika` | Operasi matematika: `akar`, `pangkat`, `mutlak`, `bulat`, `maks`, `min`, konstanta `PI` dan `E` |
| `teks` | Manipulasi teks UTF-8: `panjang`, `huruf_besar`, `huruf_kecil`, `potong`, `ganti`, `format` |
| `berkas` | Operasi I/O berkas dan folder: `baca`, `tulis`, `apakah_ada`, `hapus` |
| `waktu` | Waktu dan penjadwalan: `sekarang`, `sekarang_mili`, `tanggal`, `tunggu` |
| `sistem` | Informasi sistem operasi, arsitektur, variabel lingkungan, argumen CLI, dan masukan `tanya` |
| `json` | Serialisasi dan deserialisasi data: `urai`, `susun`, `cantik`, `valid` |
| `jaringan` | Klien, server HTTP/HTTPS TLS, dan WebSocket RFC 6455: `layani`, `layani_aman`, `layani_soket`, `layani_statis`, `ambil`, `kirim`, `status_kode` |
| `daftar` | Operasi koleksi dinamis (array): `panjang`, `tambah`, `ambil`, `sisip`, `hapus`, `petakan`, `saring`, `lipat` |
| `peta` | Struktur data pasangan kunci-nilai (hash map): `ukuran`, `kunci`, `nilai`, `apakah_ada`, `pasang`, `ambil`, `hapus` |
| `kripto` | Fungsi keamanan dan hashing: `sha256`, `sha512`, `md5`, `base64_enkode`, `base64_dekode`, `uuid`, `acak_angka`, `acak_teks` |
| `templat` | Mesin perender templat dokumen: `render`, `render_berkas` dengan sintaks `{{ kunci }}` |
| `basisdata` | Basis data dokumen lokal tertanam: `buka`, `simpan`, `ambil`, `apakah_ada`, `hapus`, `semua`, `tutup` |
| `sql` | Basis data relasional SQL tertanam (memori & berkas): `buka`, `eksekusi`, `kueri`, `tabel_daftar`, `tutup` |
| `terminal` | Utilitas konsol dan pewarnaan ANSI: `warna`, `cetak_warna`, `tebal`, `garis_bawah`, `bersihkan` |
| `arsip` | Kompresi dan ekstraksi arsip ZIP mandiri: `kompres_zip`, `ekstrak_zip` |
| `ffi` | Foreign Function Interface: `muat`, `panggil`, `bebas`, `kotak_pesan`, `suara_bip`, `pid`, `memori` |
| `antarmuka` | Antarmuka grafis desktop (GUI): `buat_jendela`, `pesan`, `konfirmasi` |

### 7.1 Pustaka Standar Murni Tingkat Tinggi (Pure Garudaku Standard Library)
Selain modul bawaan di atas, Garudaku menyertakan modul pustaka standar yang ditulis 100% menggunakan sintaks Garudaku murni (`.gku`) di dalam folder `pustaka/`:

| Modul Murni | Berkas Sumber | Deskripsi & Kemampuan Utama |
|---|---|---|
| `koleksi` | `pustaka/koleksi.gku` | Struktur data tingkat tinggi: `Tumpukan` (Stack LIFO), `Antrean` (Queue FIFO), dan `Himpunan` (Set Unik) |
| `matematika_lanjut` | `pustaka/matematika_lanjut.gku` | Komputasi lanjutan: `faktorial(n)`, `fpb(a, b)`, `kpk(a, b)`, `fibonacci(n)`, `rata_rata(data)`, `median(data)` |
| `kueri` | `pustaka/kueri.gku` | Fluent SQL Query Builder: `.pilih(...)`, `.dari(...)`, `.dimana(...)`, `.urutkan(...)`, `.batas(...)`, `.susun()` |
| `uji` | `pustaka/uji.gku` | Kerangka kerja pengujian unit: `SuiteUji`, `tegaskan`, `tegaskan_sama`, `tegaskan_tidak_sama`, `tegaskan_mengandung`, pelaporan otomatis |
| `csv` | `pustaka/csv.gku` | Pengurai dan penyusun berkas tabular: `urai`, `susun`, `baca`, `simpan` format CSV / TSV |
| `validasi` | `pustaka/validasi.gku` | Validasi data masukan: `apakah_email`, `apakah_url`, `apakah_telepon_id`, `apakah_nik`, `rentang`, `panjang_antara` |
| `http_klien` | `pustaka/http_klien.gku` | Klien HTTP tingkat tinggi: `ambil_json(url)`, `kirim_json(url, data)`, `unduh(url, jalur)` |
| `waktu_lanjut` | `pustaka/waktu_lanjut.gku` | Manajemen waktu lanjutan: Kelas `Pewaktu` (Stopwatch presisi), `nama_hari`, `nama_bulan`, `apakah_kabisat`, `jumlah_hari_bulan`, `format_tanggal_indonesia`, `format_waktu_jam` |
| `teks_lanjut` | `pustaka/teks_lanjut.gku` | Utilitas manipulasi teks: `slugify`, `ke_camel_case`, `ke_snake_case`, `ke_kebab_case`, `ke_huruf_judul`, `bantalan_kiri`, `bantalan_kanan`, `ulang`, `format_templat`, `bungkus_kata` |
| `matriks` | `pustaka/matriks.gku` | Aljabar linier murni: `buat`, `identitas`, `tambah`, `kurang`, `kali_skalar`, `kali`, `transpose`, `determinan_2x2`, `determinan_3x3`, `dot_product`, `panjang_vektor` |
| `kripto_ringan` | `pustaka/kripto_ringan.gku` | Kriptografi dan hash murni: `rot13`, `caesar_enkripsi`, `caesar_dekripsi`, `adler32`, `djb2`, `ke_heksadesimal`, `dari_heksadesimal` |
| `nusantara` | `pustaka/nusantara.gku` | Framework Web Nusantara: Kelas `Aplikasi`, `Permintaan`, `Tanggapan`, routing dinamis (`dapatkan`, `kirim`, `ubah`, `hapus`), parameter URL (`:id`), kueri URL (`?kunci=nilai`), middleware pipeline, helper respons JSON/HTML/Teks |
| `env` | `pustaka/env.gku` | Pengurai berkas lingkungan (`.env`): parsing otomatis baris `KUNCI=NILAI`, pengabaian komentar `#`, penanganan kutip, injeksi ke variabel lingkungan sistem |
| `ini` | `pustaka/ini.gku` | Pengurai konfigurasi format INI: parsing seksi `[seksi]`, pasangan `kunci = nilai`, serialisasi teks, serta pembacaan dan penyimpanan berkas disk |
| `pohon_graf` | `pustaka/pohon_graf.gku` | Struktur data lanjutan murni: Pohon Biner Pencarian (`PohonBinerPencarian` / BST) dengan penjelajahan `inorder`, `preorder`, `postorder`, dan Graf (`Graf`) dengan traversal BFS dan DFS |
| `templat_lanjut` | `pustaka/templat_lanjut.gku` | Mesin templat HTML logika-terkontrol murni: interpolasi variabel ganda `{{ variabel }}`, blok percabangan `{{ jika }}...{{ selain }}...{{ akhir_jika }}`, dan perulangan `{{ untuk item di daftar }}...{{ akhir_untuk }}` |
| `paket_manajer` | `pustaka/paket_manajer.gku` | Manajer paket & pengunci deterministik: `kunci_proyek`, `verifikasi_integritas`, `hitung_hash_berkas` (SHA-256), `simpan_kunci`, `muat_kunci` format `paket.kunci` |

---

## 8. Ekosistem Perkakas Developer Bawaan (Built-in Developer Tooling)

1. **LSP Server Mandiri (`garudaku lsp`)**:
   Implementasi Language Server Protocol standar JSON-RPC 2.0 untuk integrasi VS Code dan editor modern dengan autokomplesi, diagnostik waktu-nyata, hover documentation, dan lompat ke definisi.

2. **Generator Dokumentasi Otomatis (`garudaku dok`)**:
   Mengekstraksi anotasi dokumentasi (`///` dan `//`) dari kode sumber dan menyusun situs dokumentasi HTML mandiri.

3. **Penganalisis Kode Statis & Linter (`garudaku lint` / `garudaku telaah`)**:
   Mendeteksi variabel tak terpakai, kode mati tak terjangkau (*unreachable code*), blok pernyataan kosong, impor tak terpakai, dan ketidaksesuaian gaya penamaan.

4. **Target Kompilasi WebAssembly (`garudaku wasm` / `garudaku build --target wasm`)**:
   Mengompilasi logika Garudaku menjadi berkas biner `.wasm` standar MVP serta berkas pelari `.html` untuk eksekusi langsung di peramban web modern tanpa JavaScript. Dilengkapi generator biner WebAssembly murni 100% Garudaku di `compiler/backend/wasm/penghasil_wasm.gku`.

5. **Auditor Keamanan & Dependensi (`garudaku audit [berkas/folder]`)**:
   Analisis keamanan statis (SAST) untuk mendeteksi rahasia/token bocor, kriptografi usang (MD5), kerentanan *path traversal* (`../`), dan dependensi paket yang tidak aman.

6. **Kompilasi Multi-Arsitektur Native (Windows x86-64, Linux x86-64, Linux ARM64 / AArch64)**:
   Menghasilkan biner mesin mandiri format ELF64 ARM64 dan PE32+ tanpa GCC/Clang eksternal dengan flag `--target arm64` atau `--target linux-arm64`.

7. **Informasi Lingkungan & Status Kompiler (`garudaku info`, `garudaku --version`, `-v`, `versi`)**:
   Menampilkan ringkasan komprehensif arsitektur host, jalur biner, nomor versi rilis, status self-hosting compiler, modul pustaka bawaan, dan pustaka murni Garudaku yang terdeteksi.

8. **Pemasang Mandiri Windows (`dist/Garudaku-Setup.exe`)**:
   Installer mandiri tanpa ketergantungan pihak ketiga yang otomatis mendaftarkan `GARUDAKU_HOME`, menambahkan direktori `bin` ke variabel lingkungan `PATH` pengguna, dan menginstal pustaka standar.

---

## 9. Fitur Bahasa Modern (Modern Language Features)

Untuk mengatasi kekurangan pada bahasa-bahasa mapan (seperti Go, Rust, TypeScript, Python, dan Swift), Garudaku mengintegrasikan fitur-fitur modern tingkat pertama:

### 9.1 Null Safety: Navigasi Aman (`?.`) dan Null Coalescing (`??`)
* **Navigasi Aman (`?.`):** Mencegah *null pointer exception* / kesalahan runtime ketika mengakses properti dari objek yang berpotensi bernilai `kosong`. Jika objek kiri `kosong`, seluruh ekspresi bernilai `kosong` secara aman.
  ```garudaku
  tetapkan kota = pengguna?.profil?.alamat?.kota
  ```
* **Null Coalescing (`??`):** Memberikan nilai pengganti bawaan secara elegan jika ekspresi sebelah kiri bernilai `kosong`. Operator ini mengevaluasi secara *short-circuit* dan tidak memperlakukan `0` atau `salah` sebagai kosong.
  ```garudaku
  tetapkan nama_tampilan = nama_masukan ?? "Tamu Anonim"
  ```

### 9.2 Pembersihan Sumber Daya Otomatis (`tunda` / *Defer*)
Pernyataan `tunda` menunda eksekusi panggilan fungsi hingga cakupan fungsi saat ini berakhir (baik melalui alur normal maupun kembalian dini), dieksekusi dengan urutan LIFO (*Last-In-First-Out*).
```garudaku
fungsi proses_berkas(jalur: Teks) {
    tetapkan f = berkas.baca(jalur)
    tunda berkas.tutup(f)

    // Lakukan pemrosesan berkas...
}
```

### 9.3 Tipe Enumerasi Terpilih (`pilihan` / *Typed Enums*)
Mendeklarasikan tipe enumerasi dengan varian bernama yang aman dari tabrakan pengenal global:
```garudaku
pilihan StatusPesanan {
    Menunggu,
    Diproses,
    Dikirim,
    Selesai
}

tetapkan status = StatusPesanan.Diproses
```

### 9.4 Pencocokan Pola Komprehensif (`cocokkan` / *Pattern Matching*)
Struktur pencocokan pola ekspresif untuk menangani varian enum, literal nilai, maupun objek secara deklaratif:
```garudaku
cocokkan status {
    dengan StatusPesanan.Menunggu => tampilkan("Menunggu pembayaran"),
    dengan StatusPesanan.Diproses => {
        tampilkan("Pesanan sedang disiapkan")
    },
    dengan StatusPesanan.Dikirim => tampilkan("Kurir dalam perjalanan"),
    dengan StatusPesanan.Selesai => tampilkan("Pesanan telah sampai"),
    selain => tampilkan("Status tidak dikenal")
}
```

### 9.5 Penugasan Destrukturisasi (*Destructuring Assignment*)
Mengekstrak elemen larik atau pasangan kunci peta langsung ke variabel lokal secara ringkas:
```garudaku
// Destrukturisasi Larik
tetapkan [x, y, z] = [10, 20, 30]

// Destrukturisasi Peta
tetapkan { host, port } = konfigurasi
```

### 9.6 Diagnostik Kompiler Visual dengan Saran Tipo (Levenshtein Distance)
Compiler memberikan umpan balik kesalahan visual dengan pointer kolom presisi serta petunjuk perbaikan otomatis jika programmer salah mengetik kata kunci:
```text
[Kesalahan] Pengenal 'fungi' belum dideklarasikan di main.gku:1:1
    1 | fungi hitung() { kembalikan 1 }
      | ^
      = Bantuan: Apakah maksud Anda 'fungsi'?
```
   Aplikasi installer mandiri 64-bit yang memasang biner compiler, menyalin modul pustaka, mengonfigurasi variabel lingkungan PATH, dan mengasosiasikan ekstensi `.gku` di Registry Windows.



