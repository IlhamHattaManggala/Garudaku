package parser

import (
	"fmt"
	"strconv"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/token"
)

// Tingkat Presedensi Operator (Pratt Parsing)
const (
	_ int = iota
	LOWEST
	ASSIGN      // = += -= *= /=
	LOGICAL_OR  // ||
	LOGICAL_AND // &&
	EQUALITY    // == !=
	LESSGREATER // > >= < <=
	RANGE       // ..
	SUM         // + -
	PRODUCT     // * / %
	PREFIX      // -X, !X, +X
	CALL_INDEX  // panggil(x), arr[x]
	MEMBER      // obj.prop
)

// precedences memetakan jenis token infix ke tingkat presedensinya.
var precedences = map[token.TokenType]int{
	token.ASSIGN:       ASSIGN,
	token.PLUS_ASSIGN:  ASSIGN,
	token.MINUS_ASSIGN: ASSIGN,
	token.STAR_ASSIGN:  ASSIGN,
	token.SLASH_ASSIGN: ASSIGN,

	token.OR:       LOGICAL_OR,
	token.AND:      LOGICAL_AND,
	token.COALESCE: LOGICAL_OR,

	token.EQ:     EQUALITY,
	token.NOT_EQ: EQUALITY,

	token.LT:  LESSGREATER,
	token.LTE: LESSGREATER,
	token.GT:  LESSGREATER,
	token.GTE: LESSGREATER,

	token.DOT_DOT:  RANGE,
	token.DOT:      MEMBER,
	token.SAFE_DOT: MEMBER,

	token.PLUS:  SUM,
	token.MINUS: SUM,

	token.ASTERISK: PRODUCT,
	token.SLASH:    PRODUCT,
	token.PERCENT:  PRODUCT,

	token.LPAREN:   CALL_INDEX,
	token.LBRACKET: CALL_INDEX,
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// Parser melakukan sintaktik analisis dan membentuk pohon AST Garudaku.
type Parser struct {
	l        *lexer.Lexer
	reporter *diagnostics.Reporter

	curToken  token.Token
	peekToken token.Token

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}

// NewParser menginisialisasi parser baru.
func NewParser(l *lexer.Lexer, reporter *diagnostics.Reporter) *Parser {
	p := &Parser{
		l:              l,
		reporter:       reporter,
		prefixParseFns: make(map[token.TokenType]prefixParseFn),
		infixParseFns:  make(map[token.TokenType]infixParseFn),
	}

	// Registrasi fungsi parsing prefix
	p.registerPrefix(token.IDENT, p.parseIdentifier)
	p.registerPrefix(token.INT, p.parseIntegerLiteral)
	p.registerPrefix(token.FLOAT, p.parseFloatLiteral)
	p.registerPrefix(token.STRING, p.parseStringLiteral)
	p.registerPrefix(token.CHAR, p.parseCharLiteral)
	p.registerPrefix(token.BENAR, p.parseBooleanLiteral)
	p.registerPrefix(token.SALAH, p.parseBooleanLiteral)
	p.registerPrefix(token.KOSONG, p.parseNullLiteral)
	p.registerPrefix(token.BANG, p.parsePrefixExpr)
	p.registerPrefix(token.MINUS, p.parsePrefixExpr)
	p.registerPrefix(token.PLUS, p.parsePrefixExpr)
	p.registerPrefix(token.LPAREN, p.parseGroupedExpr)
	p.registerPrefix(token.LBRACKET, p.parseArrayLiteral)
	p.registerPrefix(token.LBRACE, p.parseMapLiteral)
	p.registerPrefix(token.FUNGSI, p.parseFunctionLiteral)

	// Registrasi fungsi parsing infix
	p.registerInfix(token.PLUS, p.parseInfixExpr)
	p.registerInfix(token.MINUS, p.parseInfixExpr)
	p.registerInfix(token.ASTERISK, p.parseInfixExpr)
	p.registerInfix(token.SLASH, p.parseInfixExpr)
	p.registerInfix(token.PERCENT, p.parseInfixExpr)
	p.registerInfix(token.EQ, p.parseInfixExpr)
	p.registerInfix(token.NOT_EQ, p.parseInfixExpr)
	p.registerInfix(token.LT, p.parseInfixExpr)
	p.registerInfix(token.LTE, p.parseInfixExpr)
	p.registerInfix(token.GT, p.parseInfixExpr)
	p.registerInfix(token.GTE, p.parseInfixExpr)
	p.registerInfix(token.AND, p.parseInfixExpr)
	p.registerInfix(token.OR, p.parseInfixExpr)
	p.registerInfix(token.COALESCE, p.parseInfixExpr)
	p.registerInfix(token.DOT_DOT, p.parseRangeExpr)
	p.registerInfix(token.DOT, p.parseMemberExpr)
	p.registerInfix(token.SAFE_DOT, p.parseSafeMemberExpr)

	p.registerInfix(token.ASSIGN, p.parseAssignExpr)
	p.registerInfix(token.PLUS_ASSIGN, p.parseAssignExpr)
	p.registerInfix(token.MINUS_ASSIGN, p.parseAssignExpr)
	p.registerInfix(token.STAR_ASSIGN, p.parseAssignExpr)
	p.registerInfix(token.SLASH_ASSIGN, p.parseAssignExpr)

	p.registerInfix(token.LPAREN, p.parseCallExpr)
	p.registerInfix(token.LBRACKET, p.parseIndexExpr)

	// Baca dua token pertama untuk mengisi curToken dan peekToken
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) registerPrefix(tokenType token.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

func (p *Parser) registerInfix(tokenType token.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("Diharapkan token '%s', tetapi menemukan '%s' (%s)",
		t.String(), p.peekToken.Type.String(), p.peekToken.Lexeme)
	if sug := diagnostics.SuggestKeyword(p.peekToken.Lexeme); sug != "" {
		p.reporter.AddErrorWithSuggestion(p.peekToken.Position, msg, sug)
	} else {
		p.reporter.AddError(p.peekToken.Position, msg)
	}
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

// ParseProgram mem-parsing seluruh berkas sumber dan menghasilkan akar simpul *ast.Program.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		Pernyataan: make([]ast.Statement, 0),
	}

	for !p.curTokenIs(token.EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Pernyataan = append(program.Pernyataan, stmt)
		}
		p.nextToken()
	}

	return program
}

// parseStatement memilih parsing pernyataan berdasarkan token saat ini.
func (p *Parser) parseStatement() ast.Statement {
	// Lewati titik koma yang berdiri sendiri
	if p.curTokenIs(token.SEMICOLON) {
		return nil
	}

	switch p.curToken.Type {
	case token.TETAPKAN:
		return p.parseVarDecl()
	case token.KONSTAN:
		return p.parseConstDecl()
	case token.TUNDA:
		return p.parseTundaStmt()
	case token.PILIHAN:
		return p.parsePilihanDecl()
	case token.COCOKKAN:
		return p.parseCocokkanStmt()
	case token.FUNGSI:
		return p.parseFunctionDecl()
	case token.JIKA:
		return p.parseIfStmt()
	case token.SELAMA:
		return p.parseWhileStmt()
	case token.UNTUK:
		return p.parseForStmt()
	case token.KEMBALIKAN:
		return p.parseReturnStmt()
	case token.BERHENTI:
		return p.parseBreakStmt()
	case token.LANJUTKAN:
		return p.parseContinueStmt()
	case token.TAMPILKAN:
		return p.parsePrintStmt()
	case token.GUNAKAN:
		return p.parseImportDecl()
	case token.KELAS:
		return p.parseClassDecl()
	case token.COBA:
		return p.parseTryCatchStmt()
	case token.LEMPAR:
		return p.parseThrowStmt()
	case token.JALANKAN:
		return p.parseGoStmt()
	case token.LBRACE:
		return p.parseBlockStmt()
	default:
		return p.parseExpressionStatement()
	}
}

// parseVarDecl: tetapkan nama [: Tipe] [= ekspresi] atau tetapkan [...] = ekspresi atau tetapkan {...} = ekspresi
func (p *Parser) parseVarDecl() ast.Statement {
	startToken := p.curToken

	if p.peekTokenIs(token.LBRACKET) {
		return p.parseDestructureArray(startToken)
	}
	if p.peekTokenIs(token.LBRACE) {
		return p.parseDestructureMap(startToken)
	}

	decl := &ast.VarDecl{Token: startToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	decl.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	// Pemeriksaan anotasi tipe opsional (: Tipe)
	if p.peekTokenIs(token.COLON) {
		p.nextToken() // lewati ':'
		decl.Type = p.parseTypeAnnotation()
	}

	// Pemeriksaan nilai awal opsional (= ekspresi)
	if p.peekTokenIs(token.ASSIGN) {
		p.nextToken() // lewati '='
		p.nextToken() // maju ke awal ekspresi
		decl.Value = p.parseExpression(LOWEST)
	}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return decl
}

// parseDestructureArray: tetapkan [a, b, c] = ekspresi
func (p *Parser) parseDestructureArray(startToken token.Token) *ast.DestructureArrayStmt {
	stmt := &ast.DestructureArrayStmt{Token: startToken}
	p.nextToken() // curToken is now LBRACKET '['

	for !p.curTokenIs(token.RBRACKET) && !p.curTokenIs(token.EOF) {
		if p.peekTokenIs(token.RBRACKET) {
			p.nextToken()
			break
		}
		p.nextToken()
		if p.curTokenIs(token.COMMA) {
			continue
		}
		if p.curTokenIs(token.IDENT) {
			stmt.Names = append(stmt.Names, &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme})
		}
	}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken() // maju ke awal ekspresi
	stmt.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseDestructureMap: tetapkan { x, y } = ekspresi
func (p *Parser) parseDestructureMap(startToken token.Token) *ast.DestructureMapStmt {
	stmt := &ast.DestructureMapStmt{Token: startToken}
	p.nextToken() // curToken is now LBRACE '{'

	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if p.peekTokenIs(token.RBRACE) {
			p.nextToken()
			break
		}
		p.nextToken()
		if p.curTokenIs(token.COMMA) {
			continue
		}
		if p.curTokenIs(token.IDENT) {
			stmt.Names = append(stmt.Names, &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme})
		}
	}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken() // maju ke awal ekspresi
	stmt.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseTundaStmt: tunda <panggilan_ekspresi>
func (p *Parser) parseTundaStmt() *ast.TundaStmt {
	stmt := &ast.TundaStmt{Token: p.curToken}
	p.nextToken()
	stmt.Call = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parsePilihanDecl: pilihan Nama { Varian1, Varian2, ... }
func (p *Parser) parsePilihanDecl() *ast.PilihanDecl {
	decl := &ast.PilihanDecl{Token: p.curToken}
	if !p.expectPeek(token.IDENT) {
		return nil
	}
	decl.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	p.nextToken()
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.COMMA) || p.curTokenIs(token.SEMICOLON) {
			p.nextToken()
			continue
		}
		if p.curTokenIs(token.IDENT) {
			decl.Variants = append(decl.Variants, &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme})
		}
		p.nextToken()
	}

	return decl
}

// parseCocokkanStmt: cocokkan target { dengan v1 => ... selain => ... }
func (p *Parser) parseCocokkanStmt() *ast.CocokkanStmt {
	stmt := &ast.CocokkanStmt{Token: p.curToken}
	p.nextToken()
	stmt.Target = p.parseExpression(LOWEST)

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	p.nextToken()

	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.COMMA) || p.curTokenIs(token.SEMICOLON) {
			p.nextToken()
			continue
		}

		if p.curTokenIs(token.DENGAN) {
			p.nextToken()
			caseItem := &ast.CocokkanCase{}
			caseItem.Pattern = p.parseExpression(LOWEST)
			if !p.expectPeek(token.ARROW) {
				return nil
			}
			p.nextToken()
			caseItem.Body = p.parseStatement()
			stmt.Cases = append(stmt.Cases, caseItem)
			p.nextToken()
		} else if p.curTokenIs(token.SELAIN) {
			if !p.expectPeek(token.ARROW) {
				return nil
			}
			p.nextToken()
			stmt.Default = p.parseStatement()
			p.nextToken()
		} else {
			p.nextToken()
		}
	}

	return stmt
}

// parseConstDecl: konstan NAMA [: Tipe] = ekspresi
func (p *Parser) parseConstDecl() *ast.ConstDecl {
	decl := &ast.ConstDecl{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	decl.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	// Tipe opsional
	if p.peekTokenIs(token.COLON) {
		p.nextToken()
		decl.Type = p.parseTypeAnnotation()
	}

	// Konstanta wajib memiliki nilai inisialisasi '='
	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken() // maju ke awal ekspresi
	decl.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return decl
}

// parseFunctionDecl: fungsi nama(p1: Tipe, p2: Tipe): TipeKembalian { ... }
func (p *Parser) parseFunctionDecl() *ast.FunctionDecl {
	decl := &ast.FunctionDecl{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	decl.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	decl.Parameters = p.parseFunctionParameters()

	// Anotasi tipe kembalian (: Tipe)
	if p.peekTokenIs(token.COLON) {
		p.nextToken() // lewati ':'
		decl.ReturnType = p.parseTypeAnnotation()
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	decl.Body = p.parseBlockStmt()
	return decl
}

func (p *Parser) parseFunctionLiteral() ast.Expression {
	lit := &ast.FunctionLiteral{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	lit.Parameters = p.parseFunctionParameters()

	// Anotasi tipe kembalian (: Tipe)
	if p.peekTokenIs(token.COLON) {
		p.nextToken() // lewati ':'
		lit.ReturnType = p.parseTypeAnnotation()
	}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	lit.Body = p.parseBlockStmt()
	return lit
}

func (p *Parser) parseFunctionParameters() []*ast.Parameter {
	params := make([]*ast.Parameter, 0)

	// Jika parameter kosong ()
	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return params
	}

	p.nextToken()

	param := p.parseSingleParameter()
	if param != nil {
		params = append(params, param)
	}

	for p.peekTokenIs(token.COMMA) {
		p.nextToken() // lewati ','
		p.nextToken() // maju ke nama parameter
		param := p.parseSingleParameter()
		if param != nil {
			params = append(params, param)
		}
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return params
}

func (p *Parser) parseSingleParameter() *ast.Parameter {
	if !p.curTokenIs(token.IDENT) {
		p.reporter.AddError(p.curToken.Position, "Diharapkan nama pengenal untuk parameter fungsi")
		return nil
	}

	param := &ast.Parameter{
		Token: p.curToken,
		Name:  &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme},
	}

	// Pemeriksaan tipe parameter opsional (: Tipe)
	if p.peekTokenIs(token.COLON) {
		p.nextToken() // lewati ':'
		param.Type = p.parseTypeAnnotation()
	}

	return param
}

// parseTypeAnnotation: Bilangan, Teks?, Daftar<Teks>, dsb.
func (p *Parser) parseTypeAnnotation() *ast.TypeAnnotation {
	p.nextToken()

	if !p.curTokenIs(token.IDENT) {
		p.reporter.AddError(p.curToken.Position, "Diharapkan nama tipe data")
		return nil
	}

	annot := &ast.TypeAnnotation{
		Token: p.curToken,
		Name:  p.curToken.Lexeme,
	}

	// Tipe generik <T1, T2>
	if p.peekTokenIs(token.LT) {
		p.nextToken() // lewati '<'
		annot.Generics = make([]*ast.TypeAnnotation, 0)

		for !p.peekTokenIs(token.GT) && !p.peekTokenIs(token.EOF) {
			genType := p.parseTypeAnnotation()
			if genType != nil {
				annot.Generics = append(annot.Generics, genType)
			}
			if p.peekTokenIs(token.COMMA) {
				p.nextToken() // lewati ','
			}
		}

		if !p.expectPeek(token.GT) {
			return nil
		}
	}

	// Nullable type ?
	if p.peekTokenIs(token.QUESTION) {
		p.nextToken() // lewati '?'
		annot.Nullable = true
	}

	return annot
}

// parseIfStmt: jika kondisi { } atau_jika ... selain { }
func (p *Parser) parseIfStmt() *ast.IfStmt {
	stmt := &ast.IfStmt{Token: p.curToken}

	p.nextToken()
	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	stmt.Consequence = p.parseBlockStmt()

	// Parsing atau_jika
	stmt.ElseIfs = make([]*ast.ElseIfClause, 0)
	for p.peekTokenIs(token.ATAU_JIKA) {
		p.nextToken() // maju ke 'atau_jika'
		clause := &ast.ElseIfClause{Token: p.curToken}

		p.nextToken()
		clause.Condition = p.parseExpression(LOWEST)

		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		clause.Conseq = p.parseBlockStmt()
		stmt.ElseIfs = append(stmt.ElseIfs, clause)
	}

	// Parsing selain
	if p.peekTokenIs(token.SELAIN) {
		p.nextToken() // maju ke 'selain'
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		stmt.Alternative = p.parseBlockStmt()
	}

	return stmt
}

// parseWhileStmt: selama kondisi { }
func (p *Parser) parseWhileStmt() *ast.WhileStmt {
	stmt := &ast.WhileStmt{Token: p.curToken}

	p.nextToken()
	stmt.Condition = p.parseExpression(LOWEST)

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStmt()
	return stmt
}

// parseForStmt: untuk var di awal..akhir { }
func (p *Parser) parseForStmt() *ast.ForStmt {
	stmt := &ast.ForStmt{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	stmt.Variable = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	if !p.expectPeek(token.DI) {
		return nil
	}

	p.nextToken()
	stmt.Iterable = p.parseExpression(LOWEST)

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	stmt.Body = p.parseBlockStmt()
	return stmt
}

// parseReturnStmt: kembalikan [ekspresi]
func (p *Parser) parseReturnStmt() *ast.ReturnStmt {
	stmt := &ast.ReturnStmt{Token: p.curToken}

	if !p.peekTokenIs(token.SEMICOLON) && !p.peekTokenIs(token.RBRACE) && !p.peekTokenIs(token.EOF) {
		p.nextToken()
		stmt.Value = p.parseExpression(LOWEST)
	}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseBreakStmt: berhenti
func (p *Parser) parseBreakStmt() *ast.BreakStmt {
	stmt := &ast.BreakStmt{Token: p.curToken}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}

// parseContinueStmt: lanjutkan
func (p *Parser) parseContinueStmt() *ast.ContinueStmt {
	stmt := &ast.ContinueStmt{Token: p.curToken}
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}

// parsePrintStmt: tampilkan(arg1, arg2)
func (p *Parser) parsePrintStmt() *ast.PrintStmt {
	stmt := &ast.PrintStmt{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	stmt.Arguments = p.parseExpressionList(token.RPAREN)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseTryCatchStmt: coba { ... } tangkap [(err)] { ... } [akhirnya { ... }]
func (p *Parser) parseTryCatchStmt() *ast.TryCatchStmt {
	stmt := &ast.TryCatchStmt{Token: p.curToken}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}
	stmt.TryBlock = p.parseBlockStmt()

	if p.peekTokenIs(token.TANGKAP) {
		p.nextToken() // maju ke 'tangkap'

		if p.peekTokenIs(token.LPAREN) {
			p.nextToken() // '('
			if !p.expectPeek(token.IDENT) {
				return nil
			}
			stmt.CatchVar = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}
			if !p.expectPeek(token.RPAREN) {
				return nil
			}
		} else if p.peekTokenIs(token.IDENT) {
			p.nextToken() // ident
			stmt.CatchVar = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}
		}

		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		stmt.CatchBlock = p.parseBlockStmt()
	}

	if p.peekTokenIs(token.AKHIRNYA) {
		p.nextToken() // maju ke 'akhirnya'
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		stmt.FinallyBlock = p.parseBlockStmt()
	}

	return stmt
}

// parseThrowStmt: lempar <ekspresi>
func (p *Parser) parseThrowStmt() *ast.ThrowStmt {
	stmt := &ast.ThrowStmt{Token: p.curToken}
	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}

// parseGoStmt: jalankan <ekspresi>
func (p *Parser) parseGoStmt() *ast.GoStmt {
	stmt := &ast.GoStmt{Token: p.curToken}
	p.nextToken()
	stmt.Call = p.parseExpression(LOWEST)

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	return stmt
}

// parseImportDecl: gunakan modul
func (p *Parser) parseImportDecl() *ast.ImportDecl {
	decl := &ast.ImportDecl{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	decl.Module = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return decl
}

// parseClassDecl: kelas Nama { ... }
func (p *Parser) parseClassDecl() *ast.ClassDecl {
	decl := &ast.ClassDecl{Token: p.curToken}

	if !p.expectPeek(token.IDENT) {
		return nil
	}
	decl.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	p.nextToken()
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if p.curTokenIs(token.SEMICOLON) {
			p.nextToken()
			continue
		}

		switch p.curToken.Type {
		case token.TETAPKAN:
			if field, ok := p.parseVarDecl().(*ast.VarDecl); ok && field != nil {
				decl.Fields = append(decl.Fields, field)
			}
		case token.BANGUN:
			decl.Constructor = p.parseConstructorDecl()
		case token.FUNGSI:
			if method := p.parseFunctionDecl(); method != nil {
				decl.Methods = append(decl.Methods, method)
			}
		default:
			p.nextToken()
			continue
		}
		p.nextToken()
	}

	return decl
}

// parseConstructorDecl: bangun(param1, param2) { ... }
func (p *Parser) parseConstructorDecl() *ast.ConstructorDecl {
	c := &ast.ConstructorDecl{Token: p.curToken}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	c.Parameters = p.parseFunctionParameters()

	if !p.expectPeek(token.LBRACE) {
		return nil
	}

	c.Body = p.parseBlockStmt()
	return c
}

// parseBlockStmt: { stmt1; stmt2; }
func (p *Parser) parseBlockStmt() *ast.BlockStmt {
	block := &ast.BlockStmt{
		Token:      p.curToken,
		Statements: make([]ast.Statement, 0),
	}

	p.nextToken()

	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	if !p.curTokenIs(token.RBRACE) {
		p.reporter.AddError(p.curToken.Position, "Diharapkan penutup blok '}' sebelum akhir berkas")
	}

	return block
}

// parseExpressionStatement: ekspresi mandiri
func (p *Parser) parseExpressionStatement() *ast.ExprStmt {
	stmt := &ast.ExprStmt{
		Expression: p.parseExpression(LOWEST),
	}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseExpression: Inti Pratt Parser
func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}

	leftExp := prefix()

	for !p.peekTokenIs(token.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}

		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

func (p *Parser) noPrefixParseFnError(t token.TokenType) {
	msg := fmt.Sprintf("Tidak ditemukan aturan parsing untuk awal ekspresi '%s' (%s)",
		t.String(), p.curToken.Lexeme)
	if sug := diagnostics.SuggestKeyword(p.curToken.Lexeme); sug != "" {
		p.reporter.AddErrorWithSuggestion(p.curToken.Position, msg, sug)
	} else {
		p.reporter.AddError(p.curToken.Position, msg)
	}
}

// --- Prefix Parsing Handlers ---

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Lexeme}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	var val int64
	var err error

	// Bersihkan garis bawah '_' pemisah digit
	cleanLexeme := p.cleanNumberLexeme(p.curToken.Lexeme)

	if len(cleanLexeme) > 2 && (cleanLexeme[:2] == "0x" || cleanLexeme[:2] == "0X") {
		val, err = strconv.ParseInt(cleanLexeme[2:], 16, 64)
	} else if len(cleanLexeme) > 2 && (cleanLexeme[:2] == "0b" || cleanLexeme[:2] == "0B") {
		val, err = strconv.ParseInt(cleanLexeme[2:], 2, 64)
	} else {
		val, err = strconv.ParseInt(cleanLexeme, 10, 64)
	}

	if err != nil {
		p.reporter.AddError(p.curToken.Position, fmt.Sprintf("Gagal mengurai bilangan bulat: %s", p.curToken.Lexeme))
		return nil
	}

	lit.Value = val
	return lit
}

func (p *Parser) parseFloatLiteral() ast.Expression {
	lit := &ast.FloatLiteral{Token: p.curToken}
	cleanLexeme := p.cleanNumberLexeme(p.curToken.Lexeme)

	val, err := strconv.ParseFloat(cleanLexeme, 64)
	if err != nil {
		p.reporter.AddError(p.curToken.Position, fmt.Sprintf("Gagal mengurai bilangan desimal: %s", p.curToken.Lexeme))
		return nil
	}

	lit.Value = val
	return lit
}

func (p *Parser) cleanNumberLexeme(s string) string {
	var res []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '_' {
			res = append(res, s[i])
		}
	}
	return string(res)
}

func (p *Parser) parseStringLiteral() ast.Expression {
	raw := p.curToken.Lexeme
	tok := p.curToken

	if strings.Contains(raw, "{") {
		interpolated := p.interpolateString(raw, tok)
		if interpolated != nil {
			return interpolated
		}
	}

	cleanVal := strings.ReplaceAll(raw, `\{`, "{")
	cleanVal = strings.ReplaceAll(cleanVal, `\}`, "}")
	return &ast.StringLiteral{Token: tok, Value: cleanVal}
}

func (p *Parser) interpolateString(raw string, tok token.Token) ast.Expression {
	type segment struct {
		isExpr bool
		expr   ast.Expression
		text   string
	}

	var segments []segment
	lastIdx := 0
	i := 0
	n := len(raw)

	for i < n {
		if (raw[i] == '\\' && i+1 < n && (raw[i+1] == '{' || raw[i+1] == '}')) ||
			(raw[i] == '{' && i+1 < n && raw[i+1] == '{') ||
			(raw[i] == '}' && i+1 < n && raw[i+1] == '}') {
			i += 2
			continue
		}

		if raw[i] == '{' {
			depth := 1
			j := i + 1
			for j < n && depth > 0 {
				if raw[j] == '\\' && j+1 < n {
					j += 2
					continue
				}
				if raw[j] == '{' {
					depth++
				} else if raw[j] == '}' {
					depth--
				}
				if depth == 0 {
					break
				}
				j++
			}

			if depth == 0 && j > i+1 {
				exprContent := strings.TrimSpace(raw[i+1 : j])
				subRep := diagnostics.NewReporter("interpolasi", exprContent)
				subLex := lexer.NewLexer("interpolasi", exprContent, subRep)
				subP := NewParser(subLex, subRep)
				parsedExpr := subP.parseExpression(LOWEST)

				if parsedExpr != nil && !subRep.HasErrors() && subP.peekToken.Type == token.EOF {
					if i > lastIdx {
						lit := raw[lastIdx:i]
						lit = strings.ReplaceAll(lit, `\{`, "{")
						lit = strings.ReplaceAll(lit, `\}`, "}")
						segments = append(segments, segment{isExpr: false, text: lit})
					}
					segments = append(segments, segment{isExpr: true, expr: parsedExpr})
					i = j + 1
					lastIdx = i
					continue
				}
			}
		}
		i++
	}

	hasExpr := false
	for _, seg := range segments {
		if seg.isExpr {
			hasExpr = true
			break
		}
	}
	if !hasExpr {
		return nil
	}

	if lastIdx < n {
		lit := raw[lastIdx:]
		lit = strings.ReplaceAll(lit, `\{`, "{")
		lit = strings.ReplaceAll(lit, `\}`, "}")
		if len(lit) > 0 {
			segments = append(segments, segment{isExpr: false, text: lit})
		}
	}

	var root ast.Expression
	firstIsExpr := len(segments) > 0 && segments[0].isExpr
	if firstIsExpr {
		root = &ast.StringLiteral{Token: tok, Value: ""}
	}

	for _, seg := range segments {
		var current ast.Expression
		if seg.isExpr {
			current = seg.expr
		} else {
			current = &ast.StringLiteral{Token: tok, Value: seg.text}
		}

		if root == nil {
			root = current
		} else {
			root = &ast.BinaryExpr{
				Token:    tok,
				Operator: "+",
				Left:     root,
				Right:    current,
			}
		}
	}

	return root
}

func (p *Parser) parseCharLiteral() ast.Expression {
	var r rune
	if len(p.curToken.Lexeme) > 0 {
		r = []rune(p.curToken.Lexeme)[0]
	}
	return &ast.CharLiteral{Token: p.curToken, Value: r}
}

func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{Token: p.curToken, Value: p.curTokenIs(token.BENAR)}
}

func (p *Parser) parseNullLiteral() ast.Expression {
	return &ast.NullLiteral{Token: p.curToken}
}

func (p *Parser) parsePrefixExpr() ast.Expression {
	expr := &ast.UnaryExpr{
		Token:    p.curToken,
		Operator: p.curToken.Lexeme,
	}

	p.nextToken()
	expr.Right = p.parseExpression(PREFIX)
	return expr
}

func (p *Parser) parseGroupedExpr() ast.Expression {
	p.nextToken()
	exp := p.parseExpression(LOWEST)

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return exp
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{
		Token:    p.curToken,
		Elements: p.parseExpressionList(token.RBRACKET),
	}
	return array
}

func (p *Parser) parseMapLiteral() ast.Expression {
	mapLit := &ast.MapLiteral{
		Token: p.curToken,
		Pairs: make([]ast.MapPair, 0),
	}

	if p.peekTokenIs(token.RBRACE) {
		p.nextToken()
		return mapLit
	}

	p.nextToken() // maju ke kunci pertama
	key := p.parseExpression(LOWEST)
	if key == nil {
		return nil
	}

	if !p.expectPeek(token.COLON) {
		return nil
	}

	p.nextToken() // maju ke nilai pertama
	val := p.parseExpression(LOWEST)
	if val == nil {
		return nil
	}

	mapLit.Pairs = append(mapLit.Pairs, ast.MapPair{Key: key, Value: val})

	for p.peekTokenIs(token.COMMA) {
		p.nextToken() // maju ke ','
		if p.peekTokenIs(token.RBRACE) {
			break // penanganan trailing comma
		}
		p.nextToken() // maju ke kunci berikutnya
		k := p.parseExpression(LOWEST)
		if k == nil {
			return nil
		}

		if !p.expectPeek(token.COLON) {
			return nil
		}

		p.nextToken() // maju ke nilai
		v := p.parseExpression(LOWEST)
		if v == nil {
			return nil
		}

		mapLit.Pairs = append(mapLit.Pairs, ast.MapPair{Key: k, Value: v})
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}

	return mapLit
}

func (p *Parser) parseExpressionList(end token.TokenType) []ast.Expression {
	list := make([]ast.Expression, 0)

	if p.peekTokenIs(end) {
		p.nextToken()
		return list
	}

	p.nextToken()
	list = append(list, p.parseExpression(LOWEST))

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		list = append(list, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(end) {
		return nil
	}

	return list
}

// --- Infix Parsing Handlers ---

func (p *Parser) parseInfixExpr(left ast.Expression) ast.Expression {
	expr := &ast.BinaryExpr{
		Token:    p.curToken,
		Operator: p.curToken.Lexeme,
		Left:     left,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(precedence)

	return expr
}

func (p *Parser) parseAssignExpr(left ast.Expression) ast.Expression {
	expr := &ast.AssignExpr{
		Token:    p.curToken,
		Operator: p.curToken.Lexeme,
		Left:     left,
	}

	p.nextToken()
	// Penugasan bersifat asosiatif kanan
	expr.Value = p.parseExpression(ASSIGN - 1)

	return expr
}

func (p *Parser) parseRangeExpr(left ast.Expression) ast.Expression {
	expr := &ast.RangeExpr{
		Token: p.curToken,
		Start: left,
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expr.End = p.parseExpression(precedence)

	return expr
}

func (p *Parser) parseCallExpr(function ast.Expression) ast.Expression {
	expr := &ast.CallExpr{
		Token:     p.curToken,
		Function:  function,
		Arguments: p.parseExpressionList(token.RPAREN),
	}
	return expr
}

func (p *Parser) parseIndexExpr(left ast.Expression) ast.Expression {
	expr := &ast.IndexExpr{
		Token: p.curToken,
		Left:  left,
	}

	p.nextToken()
	expr.Index = p.parseExpression(LOWEST)

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return expr
}

func (p *Parser) parseMemberExpr(left ast.Expression) ast.Expression {
	expr := &ast.MemberExpr{
		Token:  p.curToken, // '.'
		Object: left,
	}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	expr.Property = p.curToken.Lexeme
	return expr
}

func (p *Parser) parseSafeMemberExpr(left ast.Expression) ast.Expression {
	expr := &ast.MemberExpr{
		Token:  p.curToken, // '?.'
		Object: left,
		Safe:   true,
	}

	if !p.expectPeek(token.IDENT) {
		return nil
	}

	expr.Property = p.curToken.Lexeme
	return expr
}
