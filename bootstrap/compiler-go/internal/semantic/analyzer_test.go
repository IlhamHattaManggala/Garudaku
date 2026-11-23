package semantic

import (
	"strings"
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func analyzeSource(input string) *diagnostics.Reporter {
	reporter := diagnostics.NewReporter("test_semantic.gku", input)
	l := lexer.NewLexer("test_semantic.gku", input, reporter)
	p := parser.NewParser(l, reporter)
	prog := p.ParseProgram()

	if !reporter.HasErrors() {
		analyzer := NewAnalyzer(reporter)
		analyzer.Analyze(prog)
	}

	return reporter
}

func TestValidSemanticPrograms(t *testing.T) {
	input := `
	tetapkan nama = "Garudaku"
	tetapkan umur = 1
	konstan AKTIF: Logika = benar

	fungsi kuadrat(x: Bilangan): Bilangan {
		kembalikan x * x
	}

	tetapkan hasil = kuadrat(umur)
	tampilkan("Hasil kuadrat: " + hasil)

	jika hasil > 0 {
		tampilkan("Positif")
	} selain {
		tampilkan("Nol")
	}

	untuk i di 1..5 {
		jika i == 3 {
			lanjutkan
		}
		tampilkan(i)
	}
	`

	reporter := analyzeSource(input)
	if reporter.HasErrors() {
		t.Fatalf("program valid tidak boleh menghasilkan error:\n%s", reporter.FormatAll())
	}
}

func TestUndeclaredVariable(t *testing.T) {
	input := `
	tampilkan(variabelTidakDikenal)
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error pengenal belum dideklarasikan")
	}
	if !strings.Contains(reporter.FormatAll(), "belum dideklarasikan") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestRedeclaredVariableInSameScope(t *testing.T) {
	input := `
	tetapkan nilai = 10
	tetapkan nilai = 20
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error deklarasi ganda")
	}
	if !strings.Contains(reporter.FormatAll(), "sudah dideklarasikan sebelumnya") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestConstantModification(t *testing.T) {
	input := `
	konstan BATAS = 100
	BATAS = 200
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error modifikasi konstanta")
	}
	if !strings.Contains(reporter.FormatAll(), "tidak dapat diubah") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestTypeMismatch(t *testing.T) {
	input := `
	tetapkan nilai: Bilangan = "Ini String"
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error ketidakcocokan tipe data")
	}
	if !strings.Contains(reporter.FormatAll(), "Tipe tidak cocok") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestReturnOutsideFunction(t *testing.T) {
	input := `
	kembalikan 42
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error kembalikan di luar fungsi")
	}
	if !strings.Contains(reporter.FormatAll(), "hanya boleh berada di dalam fungsi") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestBreakOutsideLoop(t *testing.T) {
	input := `
	berhenti
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error berhenti di luar perulangan")
	}
	if !strings.Contains(reporter.FormatAll(), "hanya boleh berada di dalam perulangan") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

func TestNonBooleanCondition(t *testing.T) {
	input := `
	jika 123 {
		tampilkan("Error")
	}
	`
	reporter := analyzeSource(input)
	if !reporter.HasErrors() {
		t.Fatal("diharapkan error kondisi bukan Logika")
	}
	if !strings.Contains(reporter.FormatAll(), "harus bertipe 'Logika'") {
		t.Fatalf("pesan error tidak sesuai: %s", reporter.FormatAll())
	}
}

