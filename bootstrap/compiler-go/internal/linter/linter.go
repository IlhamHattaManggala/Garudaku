package linter

import (
	"fmt"
	"strings"
	"unicode"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/token"
)

// IssueSeverity merepresentasikan tingkat keparahan temuan linter.
type IssueSeverity string

const (
	SeverityPeringatan IssueSeverity = "PERINGATAN"
	SeverityInformasi  IssueSeverity = "INFORMASI"
)

// Issue merepresentasikan satu temuan analisis statis kode.
type Issue struct {
	Severity IssueSeverity
	Code     string
	Message  string
	Position token.Position
}

// String memformat temuan linter menjadi teks yang terstruktur.
func (i Issue) String() string {
	file := i.Position.Filename
	if file == "" {
		file = "<sumber>"
	}
	return fmt.Sprintf("[%s] [%s] %s:%d:%d: %s", i.Severity, i.Code, file, i.Position.Line, i.Position.Column, i.Message)
}

// Linter melakukan penelaahan kode statis untuk mendeteksi potensi masalah kualitas kode.
type Linter struct {
	Issues []Issue

	declaredVars    map[string]token.Position
	usedIdentifiers map[string]int
	declaredImports map[string]token.Position
	usedModules     map[string]int
}

// NewLinter membuat instance linter baru.
func NewLinter() *Linter {
	return &Linter{
		Issues:          []Issue{},
		declaredVars:    make(map[string]token.Position),
		usedIdentifiers: make(map[string]int),
		declaredImports: make(map[string]token.Position),
		usedModules:     make(map[string]int),
	}
}

// LintProgram menjalankan seluruh aturan analisis pada pohon AST program.
func (l *Linter) LintProgram(prog *ast.Program) []Issue {
	l.Issues = []Issue{}
	l.declaredVars = make(map[string]token.Position)
	l.usedIdentifiers = make(map[string]int)
	l.declaredImports = make(map[string]token.Position)
	l.usedModules = make(map[string]int)

	// Fase 1: Kumpulkan deklarasi dan penggunaan pengenal
	l.collectProgram(prog)

	// Fase 2: Validasi variabel dan impor yang tidak digunakan
	for name, pos := range l.declaredVars {
		if strings.HasPrefix(name, "_") || name == "ini" {
			continue
		}
		if l.usedIdentifiers[name] == 0 {
			l.addIssue(SeverityPeringatan, "tidak-dipakai",
				fmt.Sprintf("Variabel '%s' dideklarasikan tetapi tidak pernah digunakan.", name), pos)
		}
	}

	for mod, pos := range l.declaredImports {
		if l.usedModules[mod] == 0 && l.usedIdentifiers[mod] == 0 {
			l.addIssue(SeverityInformasi, "impor-tidak-dipakai",
				fmt.Sprintf("Modul pustaka '%s' diimpor tetapi tidak pernah dipanggil.", mod), pos)
		}
	}

	// Fase 3: Periksa kode tidak terjangkau (unreachable code) dan blok kosong
	for _, stmt := range prog.Pernyataan {
		l.inspectStatement(stmt)
	}

	return l.Issues
}

func (l *Linter) addIssue(severity IssueSeverity, code string, msg string, pos token.Position) {
	l.Issues = append(l.Issues, Issue{
		Severity: severity,
		Code:     code,
		Message:  msg,
		Position: pos,
	})
}

func (l *Linter) collectProgram(prog *ast.Program) {
	for _, stmt := range prog.Pernyataan {
		l.collectStmt(stmt)
	}
}

func (l *Linter) collectStmt(stmt ast.Statement) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.ImportDecl:
		if s.Module != nil {
			l.declaredImports[s.Module.Value] = s.Posisi()
		}
	case *ast.VarDecl:
		if s.Name != nil {
			l.declaredVars[s.Name.Value] = s.Posisi()
			l.checkNamingVar(s.Name.Value, s.Posisi())
		}
		if s.Value != nil {
			l.collectExpr(s.Value)
		}
	case *ast.ConstDecl:
		if s.Name != nil {
			l.declaredVars[s.Name.Value] = s.Posisi()
		}
		if s.Value != nil {
			l.collectExpr(s.Value)
		}
	case *ast.FunctionDecl:
		if s.Name != nil {
			l.checkNamingFunc(s.Name.Value, s.Posisi())
		}
		for _, param := range s.Parameters {
			l.declaredVars[param.Name.Value] = param.Posisi()
		}
		if s.Body != nil {
			l.collectBlock(s.Body)
		}
	case *ast.ClassDecl:
		if s.Name != nil {
			l.checkNamingClass(s.Name.Value, s.Posisi())
		}
		if s.Constructor != nil && s.Constructor.Body != nil {
			for _, param := range s.Constructor.Parameters {
				l.declaredVars[param.Name.Value] = param.Posisi()
			}
			l.collectBlock(s.Constructor.Body)
		}
		for _, m := range s.Methods {
			for _, param := range m.Parameters {
				l.declaredVars[param.Name.Value] = param.Posisi()
			}
			if m.Body != nil {
				l.collectBlock(m.Body)
			}
		}
	case *ast.IfStmt:
		l.collectExpr(s.Condition)
		if s.Consequence != nil {
			l.collectBlock(s.Consequence)
		}
		for _, elif := range s.ElseIfs {
			l.collectExpr(elif.Condition)
			if elif.Conseq != nil {
				l.collectBlock(elif.Conseq)
			}
		}
		if s.Alternative != nil {
			l.collectBlock(s.Alternative)
		}
	case *ast.WhileStmt:
		l.collectExpr(s.Condition)
		if s.Body != nil {
			l.collectBlock(s.Body)
		}
	case *ast.ForStmt:
		if s.Variable != nil {
			l.declaredVars[s.Variable.Value] = s.Variable.Posisi()
		}
		if s.Iterable != nil {
			l.collectExpr(s.Iterable)
		}
		if s.Body != nil {
			l.collectBlock(s.Body)
		}
	case *ast.BlockStmt:
		l.collectBlock(s)
	case *ast.ReturnStmt:
		if s.Value != nil {
			l.collectExpr(s.Value)
		}
	case *ast.ThrowStmt:
		if s.Value != nil {
			l.collectExpr(s.Value)
		}
	case *ast.PrintStmt:
		for _, arg := range s.Arguments {
			l.collectExpr(arg)
		}
	case *ast.ExprStmt:
		l.collectExpr(s.Expression)
	case *ast.TryCatchStmt:
		if s.TryBlock != nil {
			l.collectBlock(s.TryBlock)
		}
		if s.CatchVar != nil {
			l.declaredVars[s.CatchVar.Value] = s.CatchVar.Posisi()
		}
		if s.CatchBlock != nil {
			l.collectBlock(s.CatchBlock)
		}
		if s.FinallyBlock != nil {
			l.collectBlock(s.FinallyBlock)
		}
	case *ast.GoStmt:
		if s.Call != nil {
			l.collectExpr(s.Call)
		}
	}
}

func (l *Linter) collectBlock(b *ast.BlockStmt) {
	if b == nil {
		return
	}
	for _, stmt := range b.Statements {
		l.collectStmt(stmt)
	}
}

func (l *Linter) collectExpr(expr ast.Expression) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.Identifier:
		l.usedIdentifiers[e.Value]++
	case *ast.MemberExpr:
		l.collectExpr(e.Object)
		if ident, ok := e.Object.(*ast.Identifier); ok {
			l.usedModules[ident.Value]++
		}
	case *ast.CallExpr:
		l.collectExpr(e.Function)
		for _, arg := range e.Arguments {
			l.collectExpr(arg)
		}
	case *ast.BinaryExpr:
		l.collectExpr(e.Left)
		l.collectExpr(e.Right)
	case *ast.UnaryExpr:
		l.collectExpr(e.Right)
	case *ast.AssignExpr:
		l.collectExpr(e.Left)
		l.collectExpr(e.Value)
	case *ast.IndexExpr:
		l.collectExpr(e.Left)
		l.collectExpr(e.Index)
	case *ast.ArrayLiteral:
		for _, elem := range e.Elements {
			l.collectExpr(elem)
		}
	case *ast.MapLiteral:
		for _, p := range e.Pairs {
			l.collectExpr(p.Key)
			l.collectExpr(p.Value)
		}
	case *ast.FunctionLiteral:
		for _, p := range e.Parameters {
			l.declaredVars[p.Name.Value] = p.Posisi()
		}
		if e.Body != nil {
			l.collectBlock(e.Body)
		}
	}
}

func (l *Linter) inspectStatement(stmt ast.Statement) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.BlockStmt:
		l.inspectBlock(s)
	case *ast.FunctionDecl:
		if s.Body != nil {
			if len(s.Body.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong",
					fmt.Sprintf("Fungsi '%s' memiliki blok tubuh kosong.", s.Name.Value), s.Posisi())
			}
			l.inspectBlock(s.Body)
		}
	case *ast.IfStmt:
		if s.Consequence != nil {
			if len(s.Consequence.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok percabangan 'jika' kosong.", s.Consequence.Posisi())
			}
			l.inspectBlock(s.Consequence)
		}
		for _, elif := range s.ElseIfs {
			if elif.Conseq != nil {
				if len(elif.Conseq.Statements) == 0 {
					l.addIssue(SeverityInformasi, "blok-kosong", "Blok percabangan 'atau_jika' kosong.", elif.Conseq.Posisi())
				}
				l.inspectBlock(elif.Conseq)
			}
		}
		if s.Alternative != nil {
			if len(s.Alternative.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok alternatif 'selain' kosong.", s.Alternative.Posisi())
			}
			l.inspectBlock(s.Alternative)
		}
	case *ast.WhileStmt:
		if s.Body != nil {
			if len(s.Body.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok perulangan 'selama' kosong.", s.Body.Posisi())
			}
			l.inspectBlock(s.Body)
		}
	case *ast.ForStmt:
		if s.Body != nil {
			if len(s.Body.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok perulangan 'untuk' kosong.", s.Body.Posisi())
			}
			l.inspectBlock(s.Body)
		}
	case *ast.TryCatchStmt:
		if s.TryBlock != nil {
			if len(s.TryBlock.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok 'coba' kosong.", s.TryBlock.Posisi())
			}
			l.inspectBlock(s.TryBlock)
		}
		if s.CatchBlock != nil {
			if len(s.CatchBlock.Statements) == 0 {
				l.addIssue(SeverityInformasi, "blok-kosong", "Blok penangan 'tangkap' kosong.", s.CatchBlock.Posisi())
			}
			l.inspectBlock(s.CatchBlock)
		}
		if s.FinallyBlock != nil {
			l.inspectBlock(s.FinallyBlock)
		}
	case *ast.ClassDecl:
		if s.Constructor != nil && s.Constructor.Body != nil {
			l.inspectBlock(s.Constructor.Body)
		}
		for _, m := range s.Methods {
			if m.Body != nil {
				l.inspectBlock(m.Body)
			}
		}
	}
}

func (l *Linter) inspectBlock(b *ast.BlockStmt) {
	if b == nil {
		return
	}
	hasTerminated := false
	var termKeyword string
	var termPos token.Position

	for _, s := range b.Statements {
		if hasTerminated {
			l.addIssue(SeverityPeringatan, "kode-mati",
				fmt.Sprintf("Pernyataan tidak dapat dijangkau setelah '%s' pada baris %d.", termKeyword, termPos.Line),
				s.Posisi())
		}

		switch st := s.(type) {
		case *ast.ReturnStmt:
			hasTerminated = true
			termKeyword = "kembalikan"
			termPos = st.Posisi()
		case *ast.ThrowStmt:
			hasTerminated = true
			termKeyword = "lempar"
			termPos = st.Posisi()
		case *ast.BreakStmt:
			hasTerminated = true
			termKeyword = "berhenti"
			termPos = st.Posisi()
		case *ast.ContinueStmt:
			hasTerminated = true
			termKeyword = "lanjutkan"
			termPos = st.Posisi()
		default:
			l.inspectStatement(s)
		}
	}
}

func (l *Linter) checkNamingVar(name string, pos token.Position) {
	if len(name) > 0 && unicode.IsUpper(rune(name[0])) {
		l.addIssue(SeverityInformasi, "gaya-penamaan",
			fmt.Sprintf("Variabel '%s' sebaiknya diawali dengan huruf kecil (camelCase atau snake_case).", name), pos)
	}
}

func (l *Linter) checkNamingFunc(name string, pos token.Position) {
	if len(name) > 0 && unicode.IsUpper(rune(name[0])) {
		l.addIssue(SeverityInformasi, "gaya-penamaan",
			fmt.Sprintf("Fungsi '%s' sebaiknya diawali dengan huruf kecil (snake_case).", name), pos)
	}
}

func (l *Linter) checkNamingClass(name string, pos token.Position) {
	if len(name) > 0 && unicode.IsLower(rune(name[0])) {
		l.addIssue(SeverityInformasi, "gaya-penamaan",
			fmt.Sprintf("Kelas '%s' sebaiknya diawali dengan huruf besar (PascalCase).", name), pos)
	}
}
