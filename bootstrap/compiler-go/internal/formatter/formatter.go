package formatter

import (
	"fmt"
	"os"
	"strings"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/diagnostics"
	"garudaku/bootstrap/internal/lexer"
	"garudaku/bootstrap/internal/parser"
)

// Formatter memformat kode Garudaku menjadi bentuk kanonikal terstandar.
type Formatter struct {
	indentWidth int
}

// NewFormatter membuat instance formatter baru dengan indentasi 4 spasi standar.
func NewFormatter() *Formatter {
	return &Formatter{indentWidth: 4}
}

// FormatSource menerima teks kode mentah dan mengembalikan kode yang telah diformat.
func (f *Formatter) FormatSource(source string) (string, error) {
	reporter := diagnostics.NewReporter("format", source)
	l := lexer.NewLexer("format", source, reporter)
	p := parser.NewParser(l, reporter)
	prog := p.ParseProgram()

	if reporter.HasErrors() {
		return "", fmt.Errorf("kode sumber memiliki kesalahan sintaks:\n%s", reporter.FormatAll())
	}

	return f.Format(prog), nil
}

// FormatFile memformat berkas .gku langsung di disk jika overwrite=true.
func (f *Formatter) FormatFile(filePath string, overwrite bool) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("gagal membaca berkas '%s': %w", filePath, err)
	}

	formatted, err := f.FormatSource(string(content))
	if err != nil {
		return "", err
	}

	if overwrite {
		err = os.WriteFile(filePath, []byte(formatted), 0644)
		if err != nil {
			return "", fmt.Errorf("gagal menulis kembali ke berkas '%s': %w", filePath, err)
		}
	}

	return formatted, nil
}

// Format memformat seluruh simpul program AST.
func (f *Formatter) Format(program *ast.Program) string {
	var sb strings.Builder
	for i, stmt := range program.Pernyataan {
		if i > 0 {
			// Berikan pemisah baris ekstra antar deklarasi fungsi
			if _, isFn := stmt.(*ast.FunctionDecl); isFn {
				sb.WriteString("\n")
			}
		}
		sb.WriteString(f.formatStatement(stmt, 0))
		sb.WriteString("\n")
	}
	return sb.String()
}

func (f *Formatter) indent(level int) string {
	return strings.Repeat(" ", level*f.indentWidth)
}

func (f *Formatter) formatStatement(stmt ast.Statement, level int) string {
	ind := f.indent(level)

	switch s := stmt.(type) {
	case *ast.VarDecl:
		res := ind + "tetapkan " + s.Name.Value
		if s.Type != nil {
			res += ": " + s.Type.String()
		}
		if s.Value != nil {
			res += " = " + f.formatExpression(s.Value)
		}
		return res

	case *ast.ConstDecl:
		res := ind + "konstan " + s.Name.Value
		if s.Type != nil {
			res += ": " + s.Type.String()
		}
		res += " = " + f.formatExpression(s.Value)
		return res

	case *ast.FunctionDecl:
		var params []string
		for _, p := range s.Parameters {
			params = append(params, fmt.Sprintf("%s: %s", p.Name.Value, p.Type.String()))
		}
		res := ind + fmt.Sprintf("fungsi %s(%s)", s.Name.Value, strings.Join(params, ", "))
		if s.ReturnType != nil && s.ReturnType.Name != "Kosong" {
			res += ": " + s.ReturnType.String()
		}
		res += " " + f.formatBlock(s.Body, level)
		return res

	case *ast.IfStmt:
		res := ind + "jika " + f.formatExpression(s.Condition) + " " + f.formatBlock(s.Consequence, level)
		for _, ei := range s.ElseIfs {
			res += " atau_jika " + f.formatExpression(ei.Condition) + " " + f.formatBlock(ei.Conseq, level)
		}
		if s.Alternative != nil {
			res += " selain " + f.formatBlock(s.Alternative, level)
		}
		return res

	case *ast.WhileStmt:
		return ind + "selama " + f.formatExpression(s.Condition) + " " + f.formatBlock(s.Body, level)

	case *ast.ForStmt:
		return ind + "untuk " + s.Variable.Value + " di " + f.formatExpression(s.Iterable) + " " + f.formatBlock(s.Body, level)

	case *ast.ReturnStmt:
		if s.Value != nil {
			return ind + "kembalikan " + f.formatExpression(s.Value)
		}
		return ind + "kembalikan"

	case *ast.BreakStmt:
		return ind + "berhenti"

	case *ast.ContinueStmt:
		return ind + "lanjutkan"

	case *ast.PrintStmt:
		var args []string
		for _, a := range s.Arguments {
			args = append(args, f.formatExpression(a))
		}
		return ind + fmt.Sprintf("tampilkan(%s)", strings.Join(args, ", "))

	case *ast.ImportDecl:
		return ind + "gunakan " + s.Module.Value

	case *ast.BlockStmt:
		return f.formatBlock(s, level)

	case *ast.TryCatchStmt:
		res := ind + "coba " + f.formatBlock(s.TryBlock, level)
		if s.CatchBlock != nil {
			if s.CatchVar != nil {
				res += " tangkap (" + s.CatchVar.Value + ") " + f.formatBlock(s.CatchBlock, level)
			} else {
				res += " tangkap " + f.formatBlock(s.CatchBlock, level)
			}
		}
		if s.FinallyBlock != nil {
			res += " akhirnya " + f.formatBlock(s.FinallyBlock, level)
		}
		return res

	case *ast.ThrowStmt:
		return ind + "lempar " + f.formatExpression(s.Value)

	case *ast.GoStmt:
		return ind + "jalankan " + f.formatExpression(s.Call)

	case *ast.ExprStmt:
		return ind + f.formatExpression(s.Expression)

	default:
		return ind + stmt.String()
	}
}

func (f *Formatter) formatBlock(block *ast.BlockStmt, level int) string {
	if block == nil || len(block.Statements) == 0 {
		return "{\n" + f.indent(level) + "}"
	}

	var sb strings.Builder
	sb.WriteString("{\n")
	for _, s := range block.Statements {
		sb.WriteString(f.formatStatement(s, level+1))
		sb.WriteString("\n")
	}
	sb.WriteString(f.indent(level) + "}")
	return sb.String()
}

func (f *Formatter) formatExpression(expr ast.Expression) string {
	if expr == nil {
		return ""
	}

	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		return e.Token.Lexeme
	case *ast.FloatLiteral:
		return e.Token.Lexeme
	case *ast.StringLiteral:
		return fmt.Sprintf("%q", e.Value)
	case *ast.CharLiteral:
		return fmt.Sprintf("'%c'", e.Value)
	case *ast.BooleanLiteral:
		if e.Value {
			return "benar"
		}
		return "salah"
	case *ast.NullLiteral:
		return "kosong"
	case *ast.Identifier:
		return e.Value
	case *ast.UnaryExpr:
		return e.Operator + f.formatExpression(e.Right)
	case *ast.BinaryExpr:
		return fmt.Sprintf("%s %s %s", f.formatExpression(e.Left), e.Operator, f.formatExpression(e.Right))
	case *ast.AssignExpr:
		return fmt.Sprintf("%s %s %s", f.formatExpression(e.Left), e.Operator, f.formatExpression(e.Value))
	case *ast.RangeExpr:
		return fmt.Sprintf("%s..%s", f.formatExpression(e.Start), f.formatExpression(e.End))
	case *ast.MemberExpr:
		return fmt.Sprintf("%s.%s", f.formatExpression(e.Object), e.Property)
	case *ast.CallExpr:
		var args []string
		for _, a := range e.Arguments {
			args = append(args, f.formatExpression(a))
		}
		return fmt.Sprintf("%s(%s)", f.formatExpression(e.Function), strings.Join(args, ", "))
	case *ast.IndexExpr:
		return fmt.Sprintf("%s[%s]", f.formatExpression(e.Left), f.formatExpression(e.Index))
	case *ast.ArrayLiteral:
		var elements []string
		for _, el := range e.Elements {
			elements = append(elements, f.formatExpression(el))
		}
		return fmt.Sprintf("[%s]", strings.Join(elements, ", "))
	case *ast.MapLiteral:
		var pairs []string
		for _, p := range e.Pairs {
			pairs = append(pairs, fmt.Sprintf("%s: %s", f.formatExpression(p.Key), f.formatExpression(p.Value)))
		}
		return fmt.Sprintf("{%s}", strings.Join(pairs, ", "))
	case *ast.FunctionLiteral:
		var params []string
		for _, p := range e.Parameters {
			params = append(params, p.String())
		}
		return fmt.Sprintf("fungsi(%s) %s", strings.Join(params, ", "), f.formatBlock(e.Body, 0))
	default:
		return expr.String()
	}
}

