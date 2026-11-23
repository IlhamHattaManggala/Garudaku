package evaluator

import (
	"bytes"
	"strings"
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/semantic"
)

func evalSource(t *testing.T, input string) (Value, string) {
	reporter := diagnostics.NewReporter("test_eval.gku", input)
	l := lexer.NewLexer("test_eval.gku", input, reporter)
	p := parser.NewParser(l, reporter)
	prog := p.ParseProgram()

	if reporter.HasErrors() {
		t.Fatalf("parser error:\n%s", reporter.FormatAll())
	}

	analyzer := semantic.NewAnalyzer(reporter)
	analyzer.Analyze(prog)

	if reporter.HasErrors() {
		t.Fatalf("semantic error:\n%s", reporter.FormatAll())
	}

	var buf bytes.Buffer
	ev := NewEvaluator(&buf)
	env := NewEnvironment()
	res := ev.Eval(prog, env)

	return res, buf.String()
}

func TestEvalIntegerArithmetic(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"1 + 2 * 3", 7},
		{"(10 - 2) / 4", 2},
		{"10 % 3", 1},
		{"-5 + 10", 5},
	}

	for _, tt := range tests {
		res, _ := evalSource(t, tt.input)
		num, ok := res.(*BilanganVal)
		if !ok || num.Val != tt.expected {
			t.Errorf("eval(%s) salah: diharapkan %d, didapat %v", tt.input, tt.expected, res)
		}
	}
}

func TestEvalStringConcatenation(t *testing.T) {
	input := `
	tetapkan nama = "Garudaku"
	"Halo, " + nama
	`
	res, _ := evalSource(t, input)
	txt, ok := res.(*TeksVal)
	if !ok || txt.Val != "Halo, Garudaku" {
		t.Fatalf("konkatenasi string salah: didapat %v", res)
	}
}

func TestEvalVariablesAndAssignments(t *testing.T) {
	input := `
	tetapkan x = 10
	x += 5
	x
	`
	res, _ := evalSource(t, input)
	num, ok := res.(*BilanganVal)
	if !ok || num.Val != 15 {
		t.Fatalf("penugasan += salah: didapat %v", res)
	}
}

func TestEvalFunctionsAndRecursion(t *testing.T) {
	input := `
	fungsi faktorial(n: Bilangan): Bilangan {
		jika n <= 1 {
			kembalikan 1
		} selain {
			kembalikan n * faktorial(n - 1)
		}
	}

	faktorial(5)
	`
	res, _ := evalSource(t, input)
	num, ok := res.(*BilanganVal)
	if !ok || num.Val != 120 {
		t.Fatalf("rekursi faktorial(5) salah: diharapkan 120, didapat %v", res)
	}
}

func TestEvalForLoopAndPrint(t *testing.T) {
	input := `
	tetapkan total = 0
	untuk i di 1..5 {
		total += i
	}
	tampilkan("Total: " + total)
	`
	_, out := evalSource(t, input)
	if strings.TrimSpace(out) != "Total: 15" {
		t.Fatalf("output loop dan tampilkan salah: didapat %q", out)
	}
}

func TestEvalOOPClassAndConstructor(t *testing.T) {
	input := `
	kelas Kucing {
		tetapkan nama = ""
		tetapkan umur = 0

		bangun(namaAwal, umurAwal) {
			ini.nama = namaAwal
			ini.umur = umurAwal
		}

		fungsi sapa() {
			kembalikan "Meong, aku " + ini.nama
		}
	}

	tetapkan k = Kucing("Milo", 3)
	tampilkan(k.nama)
	tampilkan(k.sapa())
	`
	_, out := evalSource(t, input)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "Milo" || strings.TrimSpace(lines[1]) != "Meong, aku Milo" {
		t.Fatalf("hasil OOP tidak sesuai: %q", out)
	}
}

func TestEvalAssertionTegaskan(t *testing.T) {
	input := `
	tegaskan(10 > 5, "10 harus lebih besar dari 5")
	tegaskan(2 + 2 == 4, "Penjumlahan harus benar")
	`
	evalSource(t, input)
}


