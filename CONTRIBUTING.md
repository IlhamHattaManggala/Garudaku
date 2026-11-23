# PANDUAN KONTRIBUSI (CONTRIBUTING GUIDE)

Terima kasih atas ketertarikan Anda untuk berkontribusi pada pengembangan **Bahasa Pemrograman Garudaku** dan **Framework Nusantara**!

Proyek ini dibangun secara terbuka sebagai inisiatif kemandirian teknologi perangkat lunak Indonesia. Setiap bentuk kontribusi, baik berupa perbaikan bug, penambahan pustaka standar, dokumentasi, maupun pengoptimalan performa kompilasi mesin, sangat dihargai.

---

## 1. Kode Etik Komunitas

Dengan berpartisipasi dalam proyek ini, Anda setuju untuk menjunjung tinggi etika komunitas yang saling menghormati, sopan, dan inklusif sebagaimana tertuang dalam [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

---

## 2. Cara Memulai Kontribusi

1. **Fork Repositori**: Buat salinan (*fork*) repositori Garudaku ke akun GitHub Anda.
2. **Klon Repositori**:
   ```bash
   git clone https://github.com/<nama-pengguna>/Indonesiaku.git
   cd Indonesiaku
   ```
3. **Buat Cabang Fitur (Feature Branch)**:
   Gunakan nama cabang yang deskriptif dan mencerminkan perubahan:
   ```bash
   git checkout -b fitur/penambahan-modul-matriks
   ```
   atau untuk perbaikan kendala:
   ```bash
   git checkout -b perbaikan/galat-parser-percabangan
   ```

---

## 3. Standar Penulisan Kode (Coding Guidelines)

1. **Format Kanonikal**:
   Pastikan seluruh berkas kode sumber Garudaku diformat menggunakan pemformat resmi bawaan:
   ```bash
   garudaku fmt <nama_berkas.gku> -w
   ```
2. **Tata Bahasa & Penamaan**:
   - Seluruh pustaka resmi, fungsi bawaan, dan kata kunci wajib menggunakan Bahasa Indonesia baku yang jelas dan mudah dipahami.
   - Gunakan format penamaan konvensional:
     - Fungsi dan metode: `huruf_kecil_bergaris_bawah` (misal: `apakah_ada`, `ke_bilangan`).
     - Kelas dan tipe: `HurufBesarSetiapKata` (misal: `MesinTemplat`, `AplikasiNusantara`).
     - Konstanta: `HURUF_BESAR_SELURUHNYA` (misal: `VERSI_RESMI`).
3. **Anti AI Slop**:
   - Kode harus bersih, modular, dapat diuji, dan tidak berlebihan (*over-engineering*).
   - Jangan menyertakan kode duplikat atau kode mati (*dead code*).
4. **Keamanan & Validasi**:
   - Jalankan audit keamanan mandiri sebelum mengirimkan kode:
     ```bash
     garudaku audit sumber/
     ```

---

## 4. Menjalankan Pengujian Otomatis

Setiap perubahan wajib lolos seluruh pengujian unit otomatis bawaan sistem:

```bash
garudaku uji tests
```

Pastikan seluruh rangkaian pengujian berstatus lulus 100% tanpa ada penegasan yang gagal. Jika Anda menambahkan modul baru di folder `pustaka/`, sertakan berkas pengujian terkait di dalam folder `tests/` dengan format `<nama_modul>_uji.gku`.

---

## 5. Mengirimkan Pull Request (PR)

1. Pastikan seluruh berkas telah diverifikasi dan bebas dari berkas sampah sementara (*temporary files*).
2. Tuliskan pesan komit yang jelas dan informatif.
3. Kirimkan Pull Request ke cabang utama (`main`) repositori resmi.
4. Deskripsikan secara ringkas:
   - Masalah atau kebutuhan yang diselesaikan.
   - Rangkuman perubahan yang dilakukan.
   - Bukti eksekusi hasil pengujian (`garudaku uji`).

