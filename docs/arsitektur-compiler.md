# Arsitektur Compiler Garudaku (Bootstrap & Self-Hosting)

Dokumen ini menjelaskan rancangan arsitektur modular compiler Garudaku dari Generasi 0 (Bootstrap Go) hingga tercapainya kemandirian penuh (Self-Hosting Generasi 3).

---

## 1. Diagram Alur Pipeline Kompilasi

```
Berkas Sumber (.gku)
       │
       ▼
┌──────────────┐
│    Lexer     │  --> Menghasilkan token stream beserta posisi baris/kolom
└──────────────┘
       │
       ▼
┌──────────────┐
│    Parser    │  --> Recursive Descent + Pratt Parser untuk ekspresi
└──────────────┘
       │
       ▼
┌──────────────┐
│     AST      │  --> Abstract Syntax Tree yang terstruktur & terdefinisi kuat
└──────────────┘
       │
       ▼
┌──────────────┐
│  Semantics & │  --> Symbol Table, Name Resolution, Lexical Scope Check
│ Type Checker │  --> Type Inference & Static Type Validation
└──────────────┘
       │
       ▼
┌──────────────┐
│ IR Generator │  --> Intermediate Representation (Three-Address Code / Quadruples)
└──────────────┘
       │
       ▼
┌──────────────┐
│  Optimizer   │  --> Constant Folding, Dead Code Elimination, Jump Threading
└──────────────┘
       │
       ▼
┌──────────────┐
│   Backend    │  --> x86-64 Instruction Selection & Register Allocation
│  Code Gen    │  --> Direct PE32+ (Windows .exe) & ELF64 (Linux) Emitter
└──────────────┘
       │
       ▼
Native Executable Mandiri (.exe / ELF)
```

---

## 2. Struktur Modul Bootstrap Compiler (Go)

```text
bootstrap/compiler-go/
├── cmd/
│   └── garudaku/
│       └── main.go          # CLI Entry point (run, build, check, tokens, ast)
├── internal/
│   ├── token/               # Definisi token, kata kunci, dan posisi kode
│   │   ├── token.go
│   │   └── position.go
│   ├── lexer/               # Pemindai leksikal UTF-8
│   │   ├── lexer.go
│   │   └── lexer_test.go
│   ├── ast/                 # Node pohon sintaksis abstrak
│   │   ├── ast.go
│   │   ├── expr.go
│   │   └── stmt.go
│   ├── parser/              # Recursive Descent parser
│   │   ├── parser.go
│   │   └── parser_test.go
│   ├── types/               # Representasi tipe data Garudaku
│   │   └── types.go
│   ├── semantic/            # Tabel simbol & type checking
│   │   ├── scope.go
│   │   ├── symbol.go
│   │   └── checker.go
│   ├── ir/                  # Intermediate Representation
│   │   ├── instruction.go
│   │   └── generator.go
│   ├── codegen/             # Native Code Generator (x86-64)
│   │   ├── x86_64.go
│   │   ├── pe_emitter.go    # Windows PE executable format
│   │   └── elf_emitter.go   # Linux ELF executable format
│   └── diagnostics/         # Sistem laporan error & peringatan ramah pengguna
│       └── reporter.go
```

---

## 3. Tanggung Jawab Komponen

### 3.1 Token & Posisi (`internal/token`)
- Setiap token menyimpan: jenis token (`Type`), nilai teks asli (`Lexeme`), nama berkas, nomor baris, dan kolom.
- Mendukung pemetaan kata kunci bahasa Indonesia ke representasi internal.

### 3.2 Lexer (`internal/lexer`)
- Membaca stream karakter UTF-8.
- Menghandle literal teks, bilangan (desimal, heksa, biner), operator majemuk (`==`, `!=`, `<=`, dsb.), serta komentar baris dan multi-baris bersarang.
- Tidak pernah *panic* saat menemui karakter tak dikenal; melainkan mencatat diagnostik error yang jelas.

### 3.3 AST (`internal/ast`)
- Memisahkan secara ketat antara `Pernyataan` (`Statement`), `Ekspresi` (`Expression`), dan `Deklarasi` (`Declaration`).
- Setiap node mengimplementasikan interface `Node` dengan method `Posisi()` dan `String()`.

### 3.4 Parser (`internal/parser`)
- Menggunakan pendekatan *Recursive Descent Parsing* untuk struktur deklarasi dan pernyataan.
- Menggunakan *Pratt Parsing* (Precedence Climbing) untuk parsing ekspresi aritmatika dan logika guna menjamin performa tinggi dan keterbacaan kode parser.

### 3.5 Semantic & Type Checker (`internal/semantic`, `internal/types`)
- Mengelola hierarki `Scope` (lingkup global, lingkup fungsi, lingkup blok lokal).
- Memeriksa deklarasi ganda, variabel yang belum dideklarasikan, dan kecocokan tipe data.
- Menjalankan algoritma inferensi tipe ketika deklarasi tidak menyertakan tipe eksplisit.

### 3.6 Diagnostics & Error Reporting (`internal/diagnostics`)
- Format pesan kesalahan berbahasa Indonesia yang jelas, mencantumkan baris kode yang salah, nomor kolom, dan penunjuk panah (`^`).
- Contoh format:
  ```
  Kesalahan Sintaks [program.gku:4:15]: Diharapkan operator '=' setelah nama variabel
     4 | tetapkan angka : Bilangan
       |               ^
  ```

