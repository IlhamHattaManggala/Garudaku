package security

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
	"garudaku/bootstrap/internal/token"
)

type SeverityLevel string

const (
	LevelKritis     SeverityLevel = "KRITIS"
	LevelPeringatan SeverityLevel = "PERINGATAN"
	LevelInformasi  SeverityLevel = "INFORMASI"
	LevelAman       SeverityLevel = "AMAN"
)

type AuditFinding struct {
	Level    SeverityLevel
	Code     string
	Message  string
	Position token.Position
}

func (f AuditFinding) String() string {
	if f.Position.Filename != "" {
		return fmt.Sprintf("[%s] [%s] %s:%d:%d: %s", f.Level, f.Code, f.Position.Filename, f.Position.Line, f.Position.Column, f.Message)
	}
	return fmt.Sprintf("[%s] [%s] %s", f.Level, f.Code, f.Message)
}

type SecurityAuditor struct {
	Findings []AuditFinding
}

func NewSecurityAuditor() *SecurityAuditor {
	return &SecurityAuditor{Findings: []AuditFinding{}}
}

// AuditPath memeriksa keamanan berkas atau folder proyek.
func (sa *SecurityAuditor) AuditPath(targetPath string) error {
	info, err := os.Stat(targetPath)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return sa.auditFile(targetPath)
	}

	// Periksa berkas dependensi proyek jika ada
	manifestPath := filepath.Join(targetPath, "paket.json")
	if _, err := os.Stat(manifestPath); err == nil {
		sa.auditManifest(manifestPath)
	}

	// Pindai semua berkas .gku
	return filepath.Walk(targetPath, func(path string, f os.FileInfo, err error) error {
		if err != nil || f.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".gku") {
			_ = sa.auditFile(path)
		}
		return nil
	})
}

func (sa *SecurityAuditor) auditFile(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	src := string(content)

	rep := diagnostics.NewReporter(filePath, src)
	lex := lexer.NewLexer(filePath, src, rep)
	p := parser.NewParser(lex, rep)
	prog := p.ParseProgram()

	// 1. Audit Token & Pola Rahasia Hardcoded
	sa.auditRawSecrets(filePath, src)

	// 2. Audit Pohon AST
	for _, stmt := range prog.Pernyataan {
		sa.auditStatement(stmt)
	}

	return nil
}

func (sa *SecurityAuditor) auditRawSecrets(filePath string, src string) {
	lines := strings.Split(src, "\n")

	// Pola pendeteksi token rahasia
	secretPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)(api[_-]?key|secret[_-]?token|bearer)\s*[:=]\s*["']([a-zA-Z0-9_\-\.]{16,})["']`),
		regexp.MustCompile(`-----BEGIN (RSA |EC )?PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)ghp_[0-9a-zA-Z]{36}`),
	}

	for lineIdx, line := range lines {
		for _, pat := range secretPatterns {
			if pat.MatchString(line) {
				sa.Findings = append(sa.Findings, AuditFinding{
					Level: LevelKritis,
					Code:  "rahasia-bocor",
					Message: "Terdeteksi token, kunci privat, atau rahasia sensitif tertulis langsung dalam kode sumber.",
					Position: token.Position{
						Filename: filePath,
						Line:     lineIdx + 1,
						Column:   1,
					},
				})
			}
		}
	}
}

func (sa *SecurityAuditor) auditStatement(stmt ast.Statement) {
	if stmt == nil {
		return
	}
	switch s := stmt.(type) {
	case *ast.ExprStmt:
		sa.auditExpr(s.Expression)
	case *ast.VarDecl:
		if s.Value != nil {
			sa.auditExpr(s.Value)
		}
	case *ast.ConstDecl:
		if s.Value != nil {
			sa.auditExpr(s.Value)
		}
	case *ast.FunctionDecl:
		if s.Body != nil {
			for _, st := range s.Body.Statements {
				sa.auditStatement(st)
			}
		}
	case *ast.ClassDecl:
		if s.Constructor != nil && s.Constructor.Body != nil {
			for _, st := range s.Constructor.Body.Statements {
				sa.auditStatement(st)
			}
		}
		for _, m := range s.Methods {
			if m.Body != nil {
				for _, st := range m.Body.Statements {
					sa.auditStatement(st)
				}
			}
		}
	case *ast.BlockStmt:
		for _, st := range s.Statements {
			sa.auditStatement(st)
		}
	}
}

func (sa *SecurityAuditor) auditExpr(expr ast.Expression) {
	if expr == nil {
		return
	}
	switch e := expr.(type) {
	case *ast.CallExpr:
		// Deteksi pemanggilan kripto.md5
		if member, ok := e.Function.(*ast.MemberExpr); ok {
			if objIdent, isIdent := member.Object.(*ast.Identifier); isIdent {
				if objIdent.Value == "kripto" && member.Property == "md5" {
					sa.Findings = append(sa.Findings, AuditFinding{
						Level:    LevelPeringatan,
						Code:     "kripto-lemah",
						Message:  "Algoritma hash MD5 sudah usang dan rentan tabrakan (collision). Gunakan 'kripto.sha256' atau 'kripto.sha512'.",
						Position: e.Posisi(),
					})
				}
			}
		}
		// Deteksi path traversal pada string literals
		for _, arg := range e.Arguments {
			if strLit, ok := arg.(*ast.StringLiteral); ok {
				if strings.Contains(strLit.Value, "../") || strings.Contains(strLit.Value, "..\\") {
					sa.Findings = append(sa.Findings, AuditFinding{
						Level:    LevelPeringatan,
						Code:     "penelusuran-direktori",
						Message:  "Potensi celah Path Traversal '../' terdeteksi pada pemanggilan berkas/modul.",
						Position: strLit.Posisi(),
					})
				}
			}
			sa.auditExpr(arg)
		}
	case *ast.BinaryExpr:
		sa.auditExpr(e.Left)
		sa.auditExpr(e.Right)
	}
}

func (sa *SecurityAuditor) auditManifest(manifestPath string) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return
	}

	var manifest struct {
		Name         string            `json:"nama"`
		Dependencies map[string]string `json:"dependensi"`
	}

	if err := json.Unmarshal(data, &manifest); err != nil {
		return
	}

	for pkg, src := range manifest.Dependencies {
		if strings.HasPrefix(src, "http://") {
			sa.Findings = append(sa.Findings, AuditFinding{
				Level:   LevelPeringatan,
				Code:    "dependensi-tidak-aman",
				Message: fmt.Sprintf("Paket '%s' menggunakan protokol HTTP tidak terenkripsi (%s). Disarankan menggunakan HTTPS.", pkg, src),
			})
		}
	}
}

