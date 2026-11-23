# Formal Grammar EBNF — Bahasa Pemrograman Garudaku

Dokumen ini mendefinisikan tata bahasa resmi (*formal grammar*) Garudaku menggunakan notasi EBNF (ISO/IEC 14977).

---

## 1. Notasi Konvensi

- `? ... ?` : Deskripsi khusus
- `[ ... ]` : Opsional (0 atau 1 kali)
- `{ ... }` : Pengulangan (0 kali atau lebih)
- `( ... )` : Pengelompokan
- `|`       : Alternatif (pilihan)
- `" ... "` : Simbol terminal eksplisit

---

## 2. Tata Bahasa Leksikal (Lexical Grammar)

```ebnf
Huruf
    = "A" | ... | "Z" | "a" | ... | "z" | "_" ;

Digit
    = "0" | ... | "9" ;

DigitHeksa
    = Digit | "A" | ... | "F" | "a" | ... | "f" ;

DigitBiner
    = "0" | "1" ;

Pengenal
    = Huruf , { Huruf | Digit } ;

LiteralBilangan
    = LiteralDesimal | LiteralHeksa | LiteralBiner ;

LiteralDesimal
    = Digit , { Digit | "_" } ;

LiteralHeksa
    = ( "0x" | "0X" ) , DigitHeksa , { DigitHeksa | "_" } ;

LiteralBiner
    = ( "0b" | "0B" ) , DigitBiner , { DigitBiner | "_" } ;

LiteralPecahan
    = Digit , { Digit | "_" } , "." , Digit , { Digit | "_" } , [ Eksponen ] ;

Eksponen
    = ( "e" | "E" ) , [ "+" | "-" ] , Digit , { Digit } ;

LiteralTeks
    = '"' , { KarakterTeks | KarakterEscape } , '"' ;

LiteralKarakter
    = "'" , ( KarakterTunggal | KarakterEscape ) , "'" ;

KarakterEscape
    = "\" , ( "n" | "t" | "r" | "\" | '"' | "'" | "0" ) ;

LiteralLogika
    = "benar" | "salah" ;

LiteralKosong
    = "kosong" ;
```

---

## 3. Tata Bahasa Sintaksis (Syntactic Grammar)

### 3.1 Unit Program
```ebnf
Program
    = { DeklarasiAtauPernyataan } ;

DeklarasiAtauPernyataan
    = DeklarasiImpor
    | DeklarasiVariabel
    | DeklarasiKonstanta
    | DeklarasiFungsi
    | DeklarasiKelas
    | Pernyataan ;

DeklarasiImpor
    = "gunakan" , Pengenal , [ ";" ] ;
```

### 3.2 Deklarasi Variabel & Tipe
```ebnf
DeklarasiVariabel
    = "tetapkan" , Pengenal , [ ":" , TipeData ] , [ "=" , Ekspresi ] , [ ";" ] ;

DeklarasiKonstanta
    = "konstan" , Pengenal , [ ":" , TipeData ] , "=" , Ekspresi , [ ";" ] ;

TipeData
    = TipeSederhana , [ "?" ] ;

TipeSederhana
    = "Bilangan"
    | "Desimal"
    | "Teks"
    | "Karakter"
    | "Logika"
    | "Kosong"
    | TipeDaftar
    | TipePeta
    | Pengenal ;

TipeDaftar
    = "Daftar" , "<" , TipeData , ">" ;

TipePeta
    = "Peta" , "<" , TipeData , "," , TipeData , ">" ;
```

### 3.3 Deklarasi Fungsi & Kelas
```ebnf
DeklarasiFungsi
    = "fungsi" , Pengenal , "(" , [ DaftarParameter ] , ")" , [ ":" , TipeData ] , Blok ;

DaftarParameter
    = Parameter , { "," , Parameter } ;

Parameter
    = Pengenal , ":" , TipeData ;

DeklarasiKelas
    = "kelas" , Pengenal , "{" , { AnggotaKelas } , "}" ;

AnggotaKelas
    = DeklarasiVariabel
    | KonstruktorKelas
    | DeklarasiFungsi ;

KonstruktorKelas
    = "bangun" , "(" , [ DaftarParameter ] , ")" , Blok ;
```

### 3.4 Blok & Pernyataan
```ebnf
Blok
    = "{" , { DeklarasiAtauPernyataan } , "}" ;

Pernyataan
    = PernyataanBlok
    | PernyataanJika
    | PernyataanSelama
    | PernyataanUntuk
    | PernyataanKembalikan
    | PernyataanBerhenti
    | PernyataanLanjutkan
    | PernyataanTampilkan
    | PernyataanCobaTangkap
    | PernyataanLempar
    | PernyataanJalankan
    | PernyataanEkspresi ;

PernyataanBlok
    = Blok ;

PernyataanJika
    = "jika" , Ekspresi , Blok , { "atau_jika" , Ekspresi , Blok } , [ "selain" , Blok ] ;

PernyataanSelama
    = "selama" , Ekspresi , Blok ;

PernyataanUntuk
    = "untuk" , Pengenal , "di" , Ekspresi , [ ".." , Ekspresi ] , Blok ;

PernyataanKembalikan
    = "kembalikan" , [ Ekspresi ] , [ ";" ] ;

PernyataanBerhenti
    = "berhenti" , [ ";" ] ;

PernyataanLanjutkan
    = "lanjutkan" , [ ";" ] ;

PernyataanTampilkan
    = "tampilkan" , "(" , [ DaftarArgumen ] , ")" , [ ";" ] ;

PernyataanCobaTangkap
    = "coba" , Blok , [ "tangkap" , "(" , Pengenal , ")" , Blok ] , [ "akhirnya" , Blok ] ;

PernyataanLempar
    = "lempar" , Ekspresi , [ ";" ] ;

PernyataanJalankan
    = "jalankan" , PemanggilanFungsiAtauMetode , [ ";" ] ;

PernyataanEkspresi
    = Ekspresi , [ ";" ] ;
```

### 3.5 Tata Bahasa Ekspresi (Hierarki Presedensi)
```ebnf
Ekspresi
    = EkspresiPenugasan ;

EkspresiPenugasan
    = EkspresiLogikaAtau , [ OperatorPenugasan , EkspresiPenugasan ] ;

OperatorPenugasan
    = "=" | "+=" | "-=" | "*=" | "/=" ;

EkspresiLogikaAtau
    = EkspresiLogikaDan , { "||" , EkspresiLogikaDan } ;

EkspresiLogikaDan
    = EkspresiKesetaraan , { "&&" , EkspresiKesetaraan } ;

EkspresiKesetaraan
    = EkspresiRelasional , { ( "==" | "!=" ) , EkspresiRelasional } ;

EkspresiRelasional
    = EkspresiPenjumlahan , { ( "<" | "<=" | ">" | ">=" ) , EkspresiPenjumlahan } ;

EkspresiPenjumlahan
    = EkspresiPerkalian , { ( "+" | "-" ) , EkspresiPerkalian } ;

EkspresiPerkalian
    = EkspresiUner , { ( "*" | "/" | "%" ) , EkspresiUner } ;

EkspresiUner
    = ( "!" | "-" | "+" ) , EkspresiUner
    | EkspresiPrimer ;

EkspresiPrimer
    = Literal
    | Pengenal
    | "(" , Ekspresi , ")"
    | PemanggilanFungsiAtauMetode
    | PengindeksanElemen
    | AksesAnggota
    | FungsiAnonim ;

PemanggilanFungsiAtauMetode
    = EkspresiPrimer , "(" , [ DaftarArgumen ] , ")" ;

PengindeksanElemen
    = EkspresiPrimer , "[" , Ekspresi , "]" ;

AksesAnggota
    = EkspresiPrimer , "." , Pengenal ;

FungsiAnonim
    = "fungsi" , "(" , [ DaftarParameter ] , ")" , [ ":" , TipeData ] , Blok ;

DaftarArgumen
    = Ekspresi , { "," , Ekspresi } ;

Literal
    = LiteralBilangan
    | LiteralPecahan
    | LiteralTeks
    | LiteralKarakter
    | LiteralLogika
    | LiteralKosong
    | LiteralDaftar
    | LiteralPeta ;

LiteralDaftar
    = "[" , [ Ekspresi , { "," , Ekspresi } ] , "]" ;

LiteralPeta
    = "{" , [ PasanganKunciNilai , { "," , PasanganKunciNilai } ] , "}" ;

PasanganKunciNilai
    = Ekspresi , ":" , Ekspresi ;
```

