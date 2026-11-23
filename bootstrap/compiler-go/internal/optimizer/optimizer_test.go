package optimizer

import (
	"testing"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func parseForOpt(src string) *ast.Program {
	rep := diagnostics.NewReporter("opt_test.gku", src)
	lex := lexer.NewLexer("opt_test.gku", src, rep)
	p := parser.NewParser(lex, rep)
	return p.ParseProgram()
}

func TestConstantFoldingArithmetic(t *testing.T) {
	src := `
tetapkan x = 10 + 20 * 3
tetapkan teks = "Halo " + "Indonesia"
`
	prog := parseForOpt(src)
	opt := NewOptimizer(2)
	opt.OptimizeProgram(prog)

	varDecl1 := prog.Pernyataan[0].(*ast.VarDecl)
	intLit, ok := varDecl1.Value.(*ast.IntegerLiteral)
	if !ok || intLit.Value != 70 {
		t.Fatalf("Constant folding gagal untuk 10 + 20 * 3: didapat %v", varDecl1.Value)
	}

	varDecl2 := prog.Pernyataan[1].(*ast.VarDecl)
	strLit, ok := varDecl2.Value.(*ast.StringLiteral)
	if !ok || strLit.Value != "Halo Indonesia" {
		t.Fatalf("Constant folding teks gagal: didapat %v", varDecl2.Value)
	}
}

func TestDeadCodeElimination(t *testing.T) {
	src := `
fungsi tes() {
	kembalikan 100
	tetapkan mati = 50
	tampilkan(mati)
}
`
	prog := parseForOpt(src)
	opt := NewOptimizer(2)
	opt.OptimizeProgram(prog)

	fnDecl := prog.Pernyataan[0].(*ast.FunctionDecl)
	// Setelah eliminasi kode mati, hanya boleh ada 1 pernyataan (kembalikan 100) di dalam fungsi tes
	if len(fnDecl.Body.Statements) != 1 {
		t.Fatalf("Dead code elimination gagal, pernyataan tersisa: %d (seharusnya 1)", len(fnDecl.Body.Statements))
	}
}

