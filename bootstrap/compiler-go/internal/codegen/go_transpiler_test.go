package codegen

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func TestGoTranspilerAndBuild(t *testing.T) {
	source := `
fungsi fib(n: Bilangan): Bilangan {
    jika n <= 1 {
        kembalikan n
    }
    kembalikan fib(n - 1) + fib(n - 2)
}

tetapkan jumlah: Bilangan = 0
untuk i di 1..5 {
    jumlah += i
}
tetapkan hasil = fib(10)
tetapkan daftarAngka = [10, 20, 30]
tetapkan petaInfo = { "nama": "Garudaku" }
tampilkan("fib=" + hasil + ",sum=" + jumlah + ",arr=" + daftarAngka[1] + ",nama=" + petaInfo["nama"])
`
	rep := diagnostics.NewReporter("test_go.gku", source)
	lex := lexer.NewLexer("test_go.gku", source, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()
	if rep.HasErrors() {
		t.Fatalf("parse gagal: %s", rep.FormatAll())
	}

	tmpDir := t.TempDir()
	outBin := filepath.Join(tmpDir, "app_test")
	if runtime.GOOS == "windows" {
		outBin += ".exe"
	}

	if err := BuildGoBinary(prog, outBin, false); err != nil {
		t.Fatalf("BuildGoBinary gagal: %v", err)
	}

	if _, err := os.Stat(outBin); err != nil {
		t.Fatalf("binary keluaran tidak ditemukan: %v", err)
	}

	out, err := exec.Command(outBin).CombinedOutput()
	if err != nil {
		t.Fatalf("eksekusi binary gagal: %v\n%s", err, string(out))
	}
	got := strings.TrimSpace(string(out))
	want := "fib=55,sum=15,arr=20,nama=Garudaku"
	if got != want {
		t.Fatalf("output tidak sesuai: dapat %q, harap %q", got, want)
	}
}

func TestGoTranspilerClassClosureTryAndStdlib(t *testing.T) {
	source := `
gunakan teks

kelas Penghitung {
    tetapkan nilai = 0
    bangun(awal) {
        ini.nilai = awal
    }
    fungsi tambah(x) {
        ini.nilai += x
        kembalikan ini.nilai
    }
}

tetapkan p = Penghitung(10)
tetapkan hasilTambah = p.tambah(5)
tetapkan fn = fungsi(a, b) { kembalikan a + b }
tetapkan hasilFn = fn(3, 4)
tetapkan tertangkap = ""
coba {
    lempar "galat_uji"
} tangkap (e) {
    tertangkap = "" + e
}
tampilkan(teks.huruf_besar("ok") + ":" + hasilTambah + ":" + hasilFn + ":" + tertangkap)
`
	rep := diagnostics.NewReporter("test_1b.gku", source)
	lex := lexer.NewLexer("test_1b.gku", source, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()
	if rep.HasErrors() {
		t.Fatalf("parse gagal: %s", rep.FormatAll())
	}

	tmpDir := t.TempDir()
	outBin := filepath.Join(tmpDir, "app_1b")
	if runtime.GOOS == "windows" {
		outBin += ".exe"
	}

	if err := BuildGoBinary(prog, outBin, false, "."); err != nil {
		t.Fatalf("BuildGoBinary gagal: %v", err)
	}

	out, err := exec.Command(outBin).CombinedOutput()
	if err != nil {
		t.Fatalf("eksekusi binary gagal: %v\n%s", err, string(out))
	}
	got := strings.TrimSpace(string(out))
	want := "OK:15:7:galat_uji"
	if got != want {
		t.Fatalf("output tidak sesuai: dapat %q, harap %q", got, want)
	}
}
