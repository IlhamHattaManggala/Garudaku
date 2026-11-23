package lexer

import (
	"testing"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/token"
)

func TestLexerKeywordsAndOperators(t *testing.T) {
	input := `
	tetapkan nama = "Garudaku"
	konstan UMUR = 1
	jika UMUR >= 1 {
		tampilkan("Selamat datang di " + nama)
	} selain {
		tampilkan("Menunggu")
	}
	`

	expectedTokens := []struct {
		expectedType   token.TokenType
		expectedLexeme string
	}{
		{token.TETAPKAN, "tetapkan"},
		{token.IDENT, "nama"},
		{token.ASSIGN, "="},
		{token.STRING, "Garudaku"},
		{token.KONSTAN, "konstan"},
		{token.IDENT, "UMUR"},
		{token.ASSIGN, "="},
		{token.INT, "1"},
		{token.JIKA, "jika"},
		{token.IDENT, "UMUR"},
		{token.GTE, ">="},
		{token.INT, "1"},
		{token.LBRACE, "{"},
		{token.TAMPILKAN, "tampilkan"},
		{token.LPAREN, "("},
		{token.STRING, "Selamat datang di "},
		{token.PLUS, "+"},
		{token.IDENT, "nama"},
		{token.RPAREN, ")"},
		{token.RBRACE, "}"},
		{token.SELAIN, "selain"},
		{token.LBRACE, "{"},
		{token.TAMPILKAN, "tampilkan"},
		{token.LPAREN, "("},
		{token.STRING, "Menunggu"},
		{token.RPAREN, ")"},
		{token.RBRACE, "}"},
		{token.EOF, ""},
	}

	reporter := diagnostics.NewReporter("test.gku", input)
	l := NewLexer("test.gku", input, reporter)

	for i, tt := range expectedTokens {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("test [%d] - token type salah. diharapkan=%q (%s), didapat=%q (%s)",
				i, tt.expectedType.String(), tt.expectedLexeme, tok.Type.String(), tok.Lexeme)
		}
		if tok.Lexeme != tt.expectedLexeme {
			t.Fatalf("test [%d] - lexeme salah. diharapkan=%q, didapat=%q",
				i, tt.expectedLexeme, tok.Lexeme)
		}
	}

	if reporter.HasErrors() {
		t.Fatalf("tidak diharapkan ada error diagnostik: %s", reporter.FormatAll())
	}
}

func TestLexerNumbersAndRadix(t *testing.T) {
	input := `42 0xFF 0b1010 3.14 1_000_000 2.5e3`

	expected := []struct {
		tokType token.TokenType
		lexeme  string
	}{
		{token.INT, "42"},
		{token.INT, "0xFF"},
		{token.INT, "0b1010"},
		{token.FLOAT, "3.14"},
		{token.INT, "1_000_000"},
		{token.FLOAT, "2.5e3"},
		{token.EOF, ""},
	}

	reporter := diagnostics.NewReporter("test_num.gku", input)
	l := NewLexer("test_num.gku", input, reporter)

	for i, exp := range expected {
		tok := l.NextToken()
		if tok.Type != exp.tokType || tok.Lexeme != exp.lexeme {
			t.Errorf("[%d] diharapkan {Type: %s, Lexeme: %s}, didapat {Type: %s, Lexeme: %s}",
				i, exp.tokType, exp.lexeme, tok.Type, tok.Lexeme)
		}
	}
}

func TestLexerComments(t *testing.T) {
	input := `
	// Komentar satu baris
	tetapkan x = 10 // Komentar di samping
	/* Komentar multi baris
	   /* bersarang tingkat 2 */
	   kembali ke tingkat 1 */
	tetapkan y = 20
	`

	reporter := diagnostics.NewReporter("test_comment.gku", input)
	l := NewLexer("test_comment.gku", input, reporter)

	tokens := l.TokenizeAll()

	// Hanya boleh ada x=10 dan y=20
	if len(tokens) != 9 { // tetapkan, x, =, 10, tetapkan, y, =, 20, EOF
		t.Fatalf("jumlah token tidak sesuai: didapat %d", len(tokens))
	}
	if reporter.HasErrors() {
		t.Fatalf("komentar tidak boleh menghasilkan error: %s", reporter.FormatAll())
	}
}

func TestLexerDiagnostics(t *testing.T) {
	input := `
	"string tanpa penutup
	`

	reporter := diagnostics.NewReporter("test_err.gku", input)
	l := NewLexer("test_err.gku", input, reporter)
	_ = l.TokenizeAll()

	if !reporter.HasErrors() {
		t.Fatal("diharapkan reporter mencatat error string tanpa penutup")
	}

	formatted := reporter.FormatAll()
	if formatted == "" {
		t.Fatal("format pesan error tidak boleh kosong")
	}
}

