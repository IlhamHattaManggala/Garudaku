package token

// TokenType adalah tipe identifikasi untuk setiap token Garudaku.
type TokenType int

const (
	// Token Khusus
	ILLEGAL TokenType = iota
	EOF

	// Pengenal & Literal
	IDENT  // namaVariabel, sapa, dsb.
	INT    // 123, 0xFF, 0b1010
	FLOAT  // 3.14, 0.5
	STRING // "Halo Indonesia"
	CHAR   // 'a', '\n'

	// Operator Aritmatika & Penugasan
	ASSIGN     // =
	PLUS       // +
	MINUS      // -
	ASTERISK   // *
	SLASH      // /
	PERCENT    // %
	PLUS_ASSIGN  // +=
	MINUS_ASSIGN // -=
	STAR_ASSIGN  // *=
	SLASH_ASSIGN // /=

	// Operator Pembanding (Relasional & Logika)
	EQ     // ==
	NOT_EQ // !=
	LT     // <
	LTE    // <=
	GT     // >
	GTE    // >=
	BANG   // !
	AND    // &&
	OR     // ||

	// Pembatas & Tanda Baca
	LPAREN    // (
	RPAREN    // )
	LBRACE    // {
	RBRACE    // }
	LBRACKET  // [
	RBRACKET  // ]
	COMMA     // ,
	COLON     // :
	SEMICOLON // ;
	DOT       // .
	DOT_DOT   // .. (rentang/range)
	QUESTION  // ? (nullable type)
	COALESCE  // ?? (null coalescing)
	SAFE_DOT  // ?. (safe navigation)
	ARROW     // => (panah pattern matching)

	// Kata Kunci Resmi (Reserved Keywords)
	KEYWORD_BEGIN
	TETAPKAN   // tetapkan
	KONSTAN    // konstan
	JIKA       // jika
	ATAU_JIKA  // atau_jika
	SELAIN     // selain
	UNTUK      // untuk
	SELAMA     // selama
	BERHENTI   // berhenti
	LANJUTKAN  // lanjutkan
	FUNGSI     // fungsi
	KEMBALIKAN // kembalikan
	GUNAKAN    // gunakan
	KELAS      // kelas
	BANGUN     // bangun
	BENAR      // benar
	SALAH      // salah
	KOSONG     // kosong
	TAMPILKAN  // tampilkan
	DI         // di
	COBA       // coba
	TANGKAP    // tangkap
	AKHIRNYA   // akhirnya
	LEMPAR     // lempar
	JALANKAN   // jalankan
	TUNDA      // tunda
	PILIHAN    // pilihan
	COCOKKAN   // cocokkan
	DENGAN     // dengan
	KEYWORD_END
)

var tokens = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",

	IDENT:  "IDENT",
	INT:    "INT",
	FLOAT:  "FLOAT",
	STRING: "STRING",
	CHAR:   "CHAR",

	ASSIGN:       "=",
	PLUS:         "+",
	MINUS:        "-",
	ASTERISK:     "*",
	SLASH:        "/",
	PERCENT:      "%",
	PLUS_ASSIGN:  "+=",
	MINUS_ASSIGN: "-=",
	STAR_ASSIGN:  "*=",
	SLASH_ASSIGN: "/=",

	EQ:     "==",
	NOT_EQ: "!=",
	LT:     "<",
	LTE:    "<=",
	GT:     ">",
	GTE:    ">=",
	BANG:   "!",
	AND:    "&&",
	OR:     "||",

	LPAREN:    "(",
	RPAREN:    ")",
	LBRACE:    "{",
	RBRACE:    "}",
	LBRACKET:  "[",
	RBRACKET:  "]",
	COMMA:     ",",
	COLON:     ":",
	SEMICOLON: ";",
	DOT:       ".",
	DOT_DOT:   "..",
	QUESTION:  "?",
	COALESCE:  "??",
	SAFE_DOT:  "?.",
	ARROW:     "=>",

	TETAPKAN:   "tetapkan",
	KONSTAN:    "konstan",
	JIKA:       "jika",
	ATAU_JIKA:  "atau_jika",
	SELAIN:     "selain",
	UNTUK:      "untuk",
	SELAMA:     "selama",
	BERHENTI:   "berhenti",
	LANJUTKAN:  "lanjutkan",
	FUNGSI:     "fungsi",
	KEMBALIKAN: "kembalikan",
	GUNAKAN:    "gunakan",
	KELAS:      "kelas",
	BANGUN:     "bangun",
	BENAR:      "benar",
	SALAH:      "salah",
	KOSONG:     "kosong",
	TAMPILKAN:  "tampilkan",
	DI:         "di",
	COBA:       "coba",
	TANGKAP:    "tangkap",
	AKHIRNYA:   "akhirnya",
	LEMPAR:     "lempar",
	JALANKAN:   "jalankan",
	TUNDA:      "tunda",
	PILIHAN:    "pilihan",
	COCOKKAN:   "cocokkan",
	DENGAN:     "dengan",
}

// String mengembalikan representasi string dari TokenType.
func (t TokenType) String() string {
	if int(t) >= 0 && int(t) < len(tokens) {
		return tokens[t]
	}
	return "UNKNOWN"
}

// Token merepresentasikan sebuah unit leksikal dalam kode Garudaku.
type Token struct {
	Type     TokenType
	Lexeme   string
	Position Position
}

// String mengembalikan representasi format token.
func (t Token) String() string {
	return t.Type.String() + " (" + t.Lexeme + ") di " + t.Position.String()
}

// keywords memetakan string kata kunci ke TokenType masing-masing.
var keywords = map[string]TokenType{
	"tetapkan":   TETAPKAN,
	"konstan":    KONSTAN,
	"jika":       JIKA,
	"atau_jika":  ATAU_JIKA,
	"selain":     SELAIN,
	"untuk":      UNTUK,
	"selama":     SELAMA,
	"berhenti":   BERHENTI,
	"lanjutkan":  LANJUTKAN,
	"fungsi":     FUNGSI,
	"kembalikan": KEMBALIKAN,
	"gunakan":    GUNAKAN,
	"kelas":      KELAS,
	"bangun":     BANGUN,
	"benar":      BENAR,
	"salah":      SALAH,
	"kosong":     KOSONG,
	"tampilkan":  TAMPILKAN,
	"di":         DI,
	"coba":       COBA,
	"tangkap":    TANGKAP,
	"akhirnya":   AKHIRNYA,
	"lempar":     LEMPAR,
	"jalankan":   JALANKAN,
	"tunda":      TUNDA,
	"pilihan":    PILIHAN,
	"cocokkan":   COCOKKAN,
	"dengan":     DENGAN,
}

// LookupIdent memeriksa apakah sebuah identifier adalah kata kunci cadangan.
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}

// IsKeyword mengembalikan true jika TokenType adalah kata kunci.
func (t TokenType) IsKeyword() bool {
	return t > KEYWORD_BEGIN && t < KEYWORD_END
}

