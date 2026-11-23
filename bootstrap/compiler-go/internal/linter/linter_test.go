package linter

import (
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

func parseForLint(src string) *parser.Parser {
	rep := diagnostics.NewReporter("lint_test.gku", src)
	lex := lexer.NewLexer("lint_test.gku", src, rep)
	return parser.NewParser(lex, rep)
}

func TestLinterUnusedVariable(t *testing.T) {
	src := `
tetapkan variabel_menganggur = 100
tampilkan("Selesai")
`
	p := parseForLint(src)
	prog := p.ParseProgram()

	l := NewLinter()
	issues := l.LintProgram(prog)

	found := false
	for _, iss := range issues {
		if iss.Code == "tidak-dipakai" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Linter gagal mendeteksi variabel yang tidak dipakai")
	}
}

func TestLinterUnreachableCode(t *testing.T) {
	src := `
fungsi hitung() {
	kembalikan 10
	tetapkan mati = 20
	tampilkan(mati)
}
`
	p := parseForLint(src)
	prog := p.ParseProgram()

	l := NewLinter()
	issues := l.LintProgram(prog)

	found := false
	for _, iss := range issues {
		if iss.Code == "kode-mati" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Linter gagal mendeteksi kode tidak terjangkau (unreachable code)")
	}
}
