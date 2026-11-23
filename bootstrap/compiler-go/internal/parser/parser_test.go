package parser

import (
	"strings"
	"testing"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
)

func parseHelper(t *testing.T, input string) *ast.Program {
	reporter := diagnostics.NewReporter("test.gku", input)
	l := lexer.NewLexer("test.gku", input, reporter)
	p := NewParser(l, reporter)

	program := p.ParseProgram()
	if reporter.HasErrors() {
		t.Fatalf("parser menghasilkan kesalahan:\n%s", reporter.FormatAll())
	}
	return program
}

func TestVarAndConstDecl(t *testing.T) {
	input := `
	tetapkan x = 42
	tetapkan nama: Teks = "Garudaku"
	konstan PI: Desimal = 3.14
	`

	program := parseHelper(t, input)

	if len(program.Pernyataan) != 3 {
		t.Fatalf("diharapkan 3 pernyataan, didapat %d", len(program.Pernyataan))
	}

	// 1. tetapkan x = 42
	v1, ok := program.Pernyataan[0].(*ast.VarDecl)
	if !ok || v1.Name.Value != "x" {
		t.Fatalf("pernyataan 1 bukan VarDecl dengan nama 'x'")
	}
	intLit, ok := v1.Value.(*ast.IntegerLiteral)
	if !ok || intLit.Value != 42 {
		t.Fatalf("nilai v1 bukan IntegerLiteral 42")
	}

	// 2. tetapkan nama: Teks = "Garudaku"
	v2, ok := program.Pernyataan[1].(*ast.VarDecl)
	if !ok || v2.Name.Value != "nama" || v2.Type.Name != "Teks" {
		t.Fatalf("pernyataan 2 salah: %v", v2)
	}

	// 3. konstan PI: Desimal = 3.14
	c1, ok := program.Pernyataan[2].(*ast.ConstDecl)
	if !ok || c1.Name.Value != "PI" || c1.Type.Name != "Desimal" {
		t.Fatalf("pernyataan 3 bukan ConstDecl PI")
	}
}

func TestFunctionDecl(t *testing.T) {
	input := `
	fungsi tambah(a: Bilangan, b: Bilangan): Bilangan {
		kembalikan a + b
	}
	`

	program := parseHelper(t, input)

	if len(program.Pernyataan) != 1 {
		t.Fatalf("diharapkan 1 pernyataan fungsi, didapat %d", len(program.Pernyataan))
	}

	fn, ok := program.Pernyataan[0].(*ast.FunctionDecl)
	if !ok {
		t.Fatalf("bukan *ast.FunctionDecl")
	}

	if fn.Name.Value != "tambah" {
		t.Errorf("nama fungsi diharapkan 'tambah', didapat '%s'", fn.Name.Value)
	}

	if len(fn.Parameters) != 2 {
		t.Fatalf("jumlah parameter salah: didapat %d", len(fn.Parameters))
	}

	if fn.Parameters[0].Name.Value != "a" || fn.Parameters[0].Type.Name != "Bilangan" {
		t.Errorf("parameter 0 salah")
	}

	if fn.ReturnType == nil || fn.ReturnType.Name != "Bilangan" {
		t.Errorf("tipe kembalian diharapkan 'Bilangan'")
	}

	if len(fn.Body.Statements) != 1 {
		t.Fatalf("isi body fungsi diharapkan 1 statement")
	}

	ret, ok := fn.Body.Statements[0].(*ast.ReturnStmt)
	if !ok || ret.Value == nil {
		t.Fatalf("diharapkan ReturnStmt dengan nilai ekspresi")
	}
}

func TestIfElseIfElse(t *testing.T) {
	input := `
	jika nilai >= 90 {
		tampilkan("A")
	} atau_jika nilai >= 75 {
		tampilkan("B")
	} selain {
		tampilkan("C")
	}
	`

	program := parseHelper(t, input)

	if len(program.Pernyataan) != 1 {
		t.Fatalf("diharapkan 1 pernyataan jika, didapat %d", len(program.Pernyataan))
	}

	ifStmt, ok := program.Pernyataan[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("bukan *ast.IfStmt")
	}

	if len(ifStmt.ElseIfs) != 1 {
		t.Errorf("jumlah atau_jika diharapkan 1, didapat %d", len(ifStmt.ElseIfs))
	}

	if ifStmt.Alternative == nil {
		t.Errorf("cabang selain tidak boleh nil")
	}
}

func TestWhileAndForLoops(t *testing.T) {
	input := `
	selama x > 0 {
		x -= 1
		jika x == 5 {
			lanjutkan
		}
		berhenti
	}

	untuk i di 1..10 {
		tampilkan(i)
	}
	`

	program := parseHelper(t, input)

	if len(program.Pernyataan) != 2 {
		t.Fatalf("diharapkan 2 pernyataan loop, didapat %d", len(program.Pernyataan))
	}

	// Loop 1: While
	_, okWhile := program.Pernyataan[0].(*ast.WhileStmt)
	if !okWhile {
		t.Fatalf("pernyataan 0 bukan *ast.WhileStmt")
	}

	// Loop 2: For
	forStmt, okFor := program.Pernyataan[1].(*ast.ForStmt)
	if !okFor {
		t.Fatalf("pernyataan 1 bukan *ast.ForStmt")
	}

	if forStmt.Variable.Value != "i" {
		t.Errorf("variabel loop diharapkan 'i', didapat '%s'", forStmt.Variable.Value)
	}

	rangeExpr, okRange := forStmt.Iterable.(*ast.RangeExpr)
	if !okRange {
		t.Fatalf("iterable diharapkan *ast.RangeExpr")
	}
	if rangeExpr.Start.String() != "1" || rangeExpr.End.String() != "10" {
		t.Errorf("rentang salah: didapat %s", rangeExpr.String())
	}
}

func TestOperatorPrecedence(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"-a * b", "((-a) * b)"},
		{"!-a", "(!(-a))"},
		{"a + b + c", "((a + b) + c)"},
		{"a + b - c", "((a + b) - c)"},
		{"a * b * c", "((a * b) * c)"},
		{"a * b / c", "((a * b) / c)"},
		{"a + b * c", "(a + (b * c))"},
		{"a + b * c + d / e - f", "(((a + (b * c)) + (d / e)) - f)"},
		{"5 > 4 == 3 < 4", "((5 > 4) == (3 < 4))"},
		{"5 < 4 != 3 > 4", "((5 < 4) != (3 > 4))"},
		{"3 + 4 * 5 == 3 * 1 + 4 * 5", "((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))"},
		{"benar == !salah", "(benar == (!salah))"},
		{"a && b || c && d", "((a && b) || (c && d))"},
		{"(a + b) * c", "((a + b) * c)"},
		{"a + daftar[1 + 2]", "(a + daftar[(1 + 2)])"},
		{"tambah(a, b * c)", "tambah(a, (b * c))"},
	}

	for i, tt := range tests {
		program := parseHelper(t, tt.input)
		actual := strings.TrimSpace(program.Pernyataan[0].String())
		if actual != tt.expected {
			t.Errorf("[%d] presedensi salah.\ndiharapkan: %s\ndidapat:     %s", i, tt.expected, actual)
		}
	}
}

