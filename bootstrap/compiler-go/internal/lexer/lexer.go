package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/token"
)

// Lexer mengubah teks kode sumber Garudaku menjadi aliran token.
type Lexer struct {
	filename string
	source   string
	reporter *diagnostics.Reporter

	offset     int  // Posisi byte saat ini
	readOffset int  // Posisi byte berikutnya
	ch         rune // Karakter unicode saat ini

	line   int // Baris saat ini (1-based)
	column int // Kolom saat ini (1-based)
}

// NewLexer menginisialisasi Lexer baru.
func NewLexer(filename, source string, reporter *diagnostics.Reporter) *Lexer {
	l := &Lexer{
		filename: filename,
		source:   source,
		reporter: reporter,
		line:     1,
		column:   0,
	}
	l.readChar()
	return l
}

// readChar membaca satu karakter Unicode (rune) berikutnya.
func (l *Lexer) readChar() {
	if l.readOffset >= len(l.source) {
		l.ch = 0 // NUL / EOF
		l.offset = len(l.source)
	} else {
		r, width := utf8.DecodeRuneInString(l.source[l.readOffset:])
		l.ch = r
		l.offset = l.readOffset
		l.readOffset += width
	}
	l.column++
}

// peekChar mengintip karakter berikutnya tanpa memajukan posisi.
func (l *Lexer) peekChar() rune {
	if l.readOffset >= len(l.source) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.source[l.readOffset:])
	return r
}

// currentPos mengembalikan posisi leksikal saat ini.
func (l *Lexer) currentPos() token.Position {
	return token.Position{
		Filename: l.filename,
		Line:     l.line,
		Column:   l.column,
		Offset:   l.offset,
	}
}

// NextToken membaca dan mengembalikan token berikutnya.
func (l *Lexer) NextToken() token.Token {
	l.skipWhitespace()

	for {
		// Abaikan komentar baris tunggal
		if l.ch == '/' && l.peekChar() == '/' {
			l.skipLineComment()
			l.skipWhitespace()
			continue
		}
		// Abaikan komentar multi-baris bersarang
		if l.ch == '/' && l.peekChar() == '*' {
			l.skipBlockComment()
			l.skipWhitespace()
			continue
		}
		break
	}

	pos := l.currentPos()

	if l.ch == 0 {
		return token.Token{
			Type:     token.EOF,
			Lexeme:   "",
			Position: pos,
		}
	}

	var tok token.Token

	switch l.ch {
	case '=':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.EQ, Lexeme: "==", Position: pos}
		} else if l.peekChar() == '>' {
			l.readChar()
			tok = token.Token{Type: token.ARROW, Lexeme: "=>", Position: pos}
		} else {
			tok = token.Token{Type: token.ASSIGN, Lexeme: "=", Position: pos}
		}
	case '+':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.PLUS_ASSIGN, Lexeme: "+=", Position: pos}
		} else {
			tok = token.Token{Type: token.PLUS, Lexeme: "+", Position: pos}
		}
	case '-':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.MINUS_ASSIGN, Lexeme: "-=", Position: pos}
		} else {
			tok = token.Token{Type: token.MINUS, Lexeme: "-", Position: pos}
		}
	case '*':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.STAR_ASSIGN, Lexeme: "*=", Position: pos}
		} else {
			tok = token.Token{Type: token.ASTERISK, Lexeme: "*", Position: pos}
		}
	case '/':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.SLASH_ASSIGN, Lexeme: "/=", Position: pos}
		} else {
			tok = token.Token{Type: token.SLASH, Lexeme: "/", Position: pos}
		}
	case '%':
		tok = token.Token{Type: token.PERCENT, Lexeme: "%", Position: pos}
	case '!':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.NOT_EQ, Lexeme: "!=", Position: pos}
		} else {
			tok = token.Token{Type: token.BANG, Lexeme: "!", Position: pos}
		}
	case '<':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.LTE, Lexeme: "<=", Position: pos}
		} else {
			tok = token.Token{Type: token.LT, Lexeme: "<", Position: pos}
		}
	case '>':
		if l.peekChar() == '=' {
			l.readChar()
			tok = token.Token{Type: token.GTE, Lexeme: ">=", Position: pos}
		} else {
			tok = token.Token{Type: token.GT, Lexeme: ">", Position: pos}
		}
	case '&':
		if l.peekChar() == '&' {
			l.readChar()
			tok = token.Token{Type: token.AND, Lexeme: "&&", Position: pos}
		} else {
			tok = l.errorToken(pos, "Karakter tidak dikenal '&', apakah maksud Anda '&&'?")
		}
	case '|':
		if l.peekChar() == '|' {
			l.readChar()
			tok = token.Token{Type: token.OR, Lexeme: "||", Position: pos}
		} else {
			tok = l.errorToken(pos, "Karakter tidak dikenal '|', apakah maksud Anda '||'?")
		}
	case '(':
		tok = token.Token{Type: token.LPAREN, Lexeme: "(", Position: pos}
	case ')':
		tok = token.Token{Type: token.RPAREN, Lexeme: ")", Position: pos}
	case '{':
		tok = token.Token{Type: token.LBRACE, Lexeme: "{", Position: pos}
	case '}':
		tok = token.Token{Type: token.RBRACE, Lexeme: "}", Position: pos}
	case '[':
		tok = token.Token{Type: token.LBRACKET, Lexeme: "[", Position: pos}
	case ']':
		tok = token.Token{Type: token.RBRACKET, Lexeme: "]", Position: pos}
	case ',':
		tok = token.Token{Type: token.COMMA, Lexeme: ",", Position: pos}
	case ':':
		tok = token.Token{Type: token.COLON, Lexeme: ":", Position: pos}
	case ';':
		tok = token.Token{Type: token.SEMICOLON, Lexeme: ";", Position: pos}
	case '?':
		if l.peekChar() == '?' {
			l.readChar()
			tok = token.Token{Type: token.COALESCE, Lexeme: "??", Position: pos}
		} else if l.peekChar() == '.' {
			l.readChar()
			tok = token.Token{Type: token.SAFE_DOT, Lexeme: "?.", Position: pos}
		} else {
			tok = token.Token{Type: token.QUESTION, Lexeme: "?", Position: pos}
		}
	case '.':
		if l.peekChar() == '.' {
			l.readChar()
			tok = token.Token{Type: token.DOT_DOT, Lexeme: "..", Position: pos}
		} else {
			tok = token.Token{Type: token.DOT, Lexeme: ".", Position: pos}
		}
	case '"':
		return l.readString(pos)
	case '\'':
		return l.readCharLiteral(pos)
	default:
		if isLetter(l.ch) {
			return l.readIdentifier(pos)
		} else if isDigit(l.ch) {
			return l.readNumber(pos)
		} else {
			tok = l.errorToken(pos, fmt.Sprintf("Karakter tidak dikenal '%c'", l.ch))
		}
	}

	l.readChar()
	return tok
}

// TokenizeAll memindai seluruh dokumen hingga EOF dan mengembalikan slice token.
func (l *Lexer) TokenizeAll() []token.Token {
	var tokensList []token.Token
	for {
		tok := l.NextToken()
		tokensList = append(tokensList, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	return tokensList
}

// skipWhitespace melewati spasi, tab, dan baris baru.
func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		l.readChar()
	}
}

// skipLineComment melewati komentar //
func (l *Lexer) skipLineComment() {
	for l.ch != '\n' && l.ch != 0 {
		l.readChar()
	}
}

// skipBlockComment melewati komentar /* ... */ dengan dukungan bersarang
func (l *Lexer) skipBlockComment() {
	startPos := l.currentPos()
	l.readChar() // Lewati '/'
	l.readChar() // Lewati '*'

	depth := 1
	for depth > 0 && l.ch != 0 {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}

		if l.ch == '/' && l.peekChar() == '*' {
			depth++
			l.readChar()
			l.readChar()
			continue
		} else if l.ch == '*' && l.peekChar() == '/' {
			depth--
			l.readChar()
			l.readChar()
			continue
		}
		l.readChar()
	}

	if depth > 0 && l.reporter != nil {
		l.reporter.AddError(startPos, "Komentar multi-baris tidak ditutup sebelum akhir berkas")
	}
}

// readIdentifier membaca nama pengenal atau kata kunci.
func (l *Lexer) readIdentifier(pos token.Position) token.Token {
	start := l.offset
	for isLetter(l.ch) || isDigit(l.ch) {
		l.readChar()
	}
	lexeme := l.source[start:l.offset]
	tokType := token.LookupIdent(lexeme)

	return token.Token{
		Type:     tokType,
		Lexeme:   lexeme,
		Position: pos,
	}
}

// readNumber membaca literal bilangan (desimal, heksa, biner, atau desimal berpecahan).
func (l *Lexer) readNumber(pos token.Position) token.Token {
	start := l.offset
	isFloat := false

	// Basis heksadesimal (0x...)
	if l.ch == '0' && (l.peekChar() == 'x' || l.peekChar() == 'X') {
		l.readChar() // '0'
		l.readChar() // 'x'
		for isHexDigit(l.ch) || l.ch == '_' {
			l.readChar()
		}
		return token.Token{
			Type:     token.INT,
			Lexeme:   l.source[start:l.offset],
			Position: pos,
		}
	}

	// Basis biner (0b...)
	if l.ch == '0' && (l.peekChar() == 'b' || l.peekChar() == 'B') {
		l.readChar() // '0'
		l.readChar() // 'b'
		for l.ch == '0' || l.ch == '1' || l.ch == '_' {
			l.readChar()
		}
		return token.Token{
			Type:     token.INT,
			Lexeme:   l.source[start:l.offset],
			Position: pos,
		}
	}

	// Bilangan desimal bulat atau pecahan
	for isDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}

	// Periksa apakah ada titik desimal (dan bukan rentang ..)
	if l.ch == '.' && l.peekChar() != '.' && isDigit(l.peekChar()) {
		isFloat = true
		l.readChar() // Lewati '.'
		for isDigit(l.ch) || l.ch == '_' {
			l.readChar()
		}
	}

	// Periksa notasi eksponen (e.g. 1e10, 2.5e-3)
	if l.ch == 'e' || l.ch == 'E' {
		isFloat = true
		l.readChar()
		if l.ch == '+' || l.ch == '-' {
			l.readChar()
		}
		for isDigit(l.ch) {
			l.readChar()
		}
	}

	tokType := token.INT
	if isFloat {
		tokType = token.FLOAT
	}

	return token.Token{
		Type:     tokType,
		Lexeme:   l.source[start:l.offset],
		Position: pos,
	}
}

func (l *Lexer) isTripleQuote() bool {
	if l.ch != '"' {
		return false
	}
	if l.readOffset >= len(l.source) {
		return false
	}
	r1, w1 := utf8.DecodeRuneInString(l.source[l.readOffset:])
	if r1 != '"' {
		return false
	}
	nextOffset := l.readOffset + w1
	if nextOffset >= len(l.source) {
		return false
	}
	r2, _ := utf8.DecodeRuneInString(l.source[nextOffset:])
	return r2 == '"'
}

// readString membaca literal teks diapit tanda petik dua "".
func (l *Lexer) readString(pos token.Position) token.Token {
	if l.isTripleQuote() {
		return l.readMultilineString(pos)
	}

	var sb strings.Builder
	l.readChar() // Lewati tanda kutip pembuka "

	for l.ch != '"' && l.ch != 0 {
		if l.ch == '\n' {
			l.line++
			l.column = 0
		}

		if l.ch == '\\' {
			l.readChar()
			switch l.ch {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '"':
				sb.WriteByte('"')
			case '\\':
				sb.WriteByte('\\')
			case '0':
				sb.WriteByte(0)
			case 'x':
				hexStr := ""
				l.readChar()
				if isHexDigit(l.ch) {
					hexStr += string(l.ch)
					l.readChar()
					if isHexDigit(l.ch) {
						hexStr += string(l.ch)
					}
				}
				if val, err := strconv.ParseUint(hexStr, 16, 8); err == nil {
					sb.WriteByte(byte(val))
				} else {
					sb.WriteString("\\x" + hexStr)
				}
			case '{', '}':
				sb.WriteByte('\\')
				sb.WriteRune(l.ch)
			default:
				if l.reporter != nil {
					l.reporter.AddWarning(l.currentPos(), fmt.Sprintf("Escape sequence tidak dikenal '\\%c'", l.ch))
				}
				sb.WriteRune(l.ch)
			}
		} else {
			sb.WriteRune(l.ch)
		}
		l.readChar()
	}

	if l.ch == 0 {
		if l.reporter != nil {
			l.reporter.AddError(pos, "Literal teks tidak ditutup tanda kutip ganda sebelum akhir berkas")
		}
		return token.Token{
			Type:     token.ILLEGAL,
			Lexeme:   sb.String(),
			Position: pos,
		}
	}

	l.readChar() // Lewati tanda kutip penutup "

	return token.Token{
		Type:     token.STRING,
		Lexeme:   sb.String(),
		Position: pos,
	}
}

// readMultilineString membaca literal teks multi-baris diapit tiga tanda petik ganda """...""".
func (l *Lexer) readMultilineString(pos token.Position) token.Token {
	var sb strings.Builder
	l.readChar() // Kutip 1
	l.readChar() // Kutip 2
	l.readChar() // Kutip 3

	// Lewati baris baru awal tepat setelah """ pembuka jika ada
	if l.ch == '\r' && l.peekChar() == '\n' {
		l.readChar()
		l.readChar()
		l.line++
		l.column = 0
	} else if l.ch == '\n' {
		l.readChar()
		l.line++
		l.column = 0
	}

	for l.ch != 0 {
		if l.isTripleQuote() {
			l.readChar() // Kutip 1 penutup
			l.readChar() // Kutip 2 penutup
			l.readChar() // Kutip 3 penutup
			return token.Token{
				Type:     token.STRING,
				Lexeme:   sb.String(),
				Position: pos,
			}
		}

		if l.ch == '\n' {
			l.line++
			l.column = 0
		}
		sb.WriteRune(l.ch)
		l.readChar()
	}

	if l.reporter != nil {
		l.reporter.AddError(pos, "Literal teks multi-baris (\"\"\") tidak ditutup sebelum akhir berkas")
	}
	return token.Token{
		Type:     token.ILLEGAL,
		Lexeme:   sb.String(),
		Position: pos,
	}
}

// readCharLiteral membaca literal karakter tunggal diapit tanda petik tunggal ''.
func (l *Lexer) readCharLiteral(pos token.Position) token.Token {
	l.readChar() // Lewati '
	if l.ch == '\'' {
		if l.reporter != nil {
			l.reporter.AddError(pos, "Literal karakter tidak boleh kosong")
		}
		l.readChar()
		return token.Token{Type: token.ILLEGAL, Lexeme: "", Position: pos}
	}

	var chVal rune
	if l.ch == '\\' {
		l.readChar()
		switch l.ch {
		case 'n':
			chVal = '\n'
		case 't':
			chVal = '\t'
		case 'r':
			chVal = '\r'
		case '\'':
			chVal = '\''
		case '\\':
			chVal = '\\'
		case '0':
			chVal = 0
		default:
			chVal = l.ch
		}
	} else {
		chVal = l.ch
	}
	l.readChar()

	if l.ch != '\'' {
		if l.reporter != nil {
			l.reporter.AddError(pos, "Literal karakter harus ditutup tanda petik tunggal")
		}
		return token.Token{Type: token.ILLEGAL, Lexeme: string(chVal), Position: pos}
	}
	l.readChar() // Lewati '

	return token.Token{
		Type:     token.CHAR,
		Lexeme:   string(chVal),
		Position: pos,
	}
}

func (l *Lexer) errorToken(pos token.Position, message string) token.Token {
	if l.reporter != nil {
		l.reporter.AddError(pos, message)
	}
	return token.Token{
		Type:     token.ILLEGAL,
		Lexeme:   string(l.ch),
		Position: pos,
	}
}

func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

