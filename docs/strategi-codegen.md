# Strategi Native Code Generation & Runtime Mandiri Garudaku

Dokumen ini menetapkan strategi teknis untuk menghasilkan *native executable* tanpa bergantung pada compiler eksternal (seperti GCC, Clang, atau MSVC) serta strategi manajemen memori runtime.

---

## 1. Analisis Kebutuhan Native Mandiri

Berdasarkan *Master Project Prompt*, Garudaku:
1. **Tidak boleh** menjadi transpiler permanen ke bahasa lain (C, Python, JS).
2. **Tidak boleh** bergantung pada Go runtime di distribusi akhir.
3. Menghasilkan biner berekstensi `.exe` pada Windows dan berkas ELF pada Linux untuk arsitektur CPU target awal: **x86-64 (AMD64)**.

---

## 2. Strategi Penghasil Mesin (Machine Code Generation)

Terdapat 2 fase dalam pengembangan generator kode mesin:

### Fase A: Intermediate Representation (IR)
Sebelum menyentuh instruksi spesifik mesin x86-64, compiler menerjemahkan AST menjadi bentuk perantara (IR) berbasis *Three-Address Code (TAC)*:
- Format IR: `t1 = a + b`, `jika_salah t1 lompat L1`, `panggil sapa(t1)`.
- Keuntungan:
  1. Frontend (Lexer/Parser) sepenuhnya terisolasi dari arsitektur CPU.
  2. Optimasi umum (Constant Folding, Dead Code Elimination) dilakukan di level IR.
  3. Mendukung multi-target CPU di masa depan (x86-64, ARM64, RISC-V).

### Fase B: Direct Binary Emission (x86-64 PE32+ & ELF64)
Alih-alih memanggil assembler/linker eksternal (yang membuat pengguna harus memasang MinGW atau Visual Studio), compiler Garudaku mengimplementasikan:
1. **x86-64 Instruction Encoder**:
   - Menerjemahkan instruksi IR ke *byte* opcode x86-64 asli (REX prefixes, ModR/M, SIB, Displacement, Immediate).
   - Menggunakan alokasi register linier (*Linear Scan Register Allocation*) atau *Graph Coloring*.
2. **PE32+ Header & Section Builder (Windows)**:
   - Membuat struktur berkas `.exe` Windows standar: DOS Header, PE Header, Optional Header (PE32+), Section Table (`.text` untuk kode instruksi, `.rdata` untuk string konstan, `.data` untuk variabel global).
   - Menghubungkan *Import Directory Table* ke pustaka dasar sistem Windows (`kernel32.dll`, misalnya fungsi `WriteFile`, `GetStdHandle`, `ExitProcess`, `VirtualAlloc`).
3. **ELF64 Header & Segment Builder (Linux)**:
   - Membuat ELF Header, Program Header Table (`PT_LOAD`), dan langsung memanggil syscall Linux x86-64 (`sys_write = 1`, `sys_mmap = 9`, `sys_exit = 60`) via instruksi `syscall`.
   - Menjadikan biner Linux berstatus *pure static binary without libc dependency*!

---

## 3. Strategi Runtime dan Manajemen Memori

### 3.1 Pustaka Runtime Minimal
Runtime Garudaku adalah sekumpulan kode berukuran kecil (< 64 KB) yang ditautkan langsung ke dalam executable yang dihasilkan:
- **Titik Masuk (_start / mainCRTStartup)**: Menyiapkan stack, membaca argumen baris perintah, menginisialisasi alokator memori, memanggil fungsi utama Garudaku, dan memanggil fungsi keluar sistem (*exit*).
- **Sub-sistem I/O**:
  - `tampilkan(...)`: Mengonversi nilai ke representasi teks UTF-8 dan mengirimkannya ke `stdout`.

### 3.2 Strategi Manajemen Memori
Garudaku menerapkan strategi memori dua lapis:
1. **Stack Allocation**: Semua tipe primitif (`Bilangan`, `Desimal`, `Logika`, `Karakter`) dialokasikan langsung di stack atau register CPU tanpa *overhead* memori.
2. **Heap Memory Allocator**:
   - Alokator dasar menggunakan sistem halaman virtual OS (`VirtualAlloc` pada Windows, `sys_mmap` pada Linux).
   - Pengelolaan objek heap (seperti `Teks`, `Daftar`, objek `kelas`) pada tahap awal menggunakan alokator blok berbasis *Free-List* dengan pelacakan ukuran (*sized chunks*).
   - Strategi pembersihan memori:
     - Tahap Generasi 0 & 1: *Arena Allocator* dan *Automatic Reference Counting (ARC)* untuk struktur data dinamis.
     - Tahap Generasi 2+: *Mark-and-Sweep Garbage Collector* mandiri yang diintegrasikan ke runtime native.

---

## 4. Rencana Transisi Bootstrap (Tahap Self-Hosting)

| Generasi | Implementasi Compiler | Runtime | Kebutuhan Lingkungan |
|---|---|---|---|
| **Gen 0** | Go (Compiler Bootstrap) | Kode Assembly x86-64 embedded | Mesin pengembang (Go terinstal) |
| **Gen 1** | Garudaku (`.gku`) | Runtime native Garudaku | Menghasilkan `.exe` mandiri via Gen 0 |
| **Gen 2** | Garudaku (`.gku`) | Runtime native Garudaku | Di-compile oleh Gen 1 |
| **Gen 3** | Garudaku (`.gku`) | Runtime native Garudaku | Distribusi publik, **0% dependensi Go** |

