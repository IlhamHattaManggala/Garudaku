package optimizer

import (
	"fmt"

	"garudaku/bootstrap/internal/ast"
	"garudaku/bootstrap/internal/token"
)

// Optimizer melakukan optimasi performa kode pada level AST (Abstract Syntax Tree).
type Optimizer struct {
	Level int // 0: Tanpa optimasi, 1: Lipatan konstan, 2: Lipatan konstan + eliminasi kode mati
}

// NewOptimizer membuat instance optimizer baru dengan tingkat optimasi tertentu.
func NewOptimizer(level int) *Optimizer {
	return &Optimizer{Level: level}
}

// OptimizeProgram mengoptimasi seluruh pernyataan dalam pohon AST program.
func (opt *Optimizer) OptimizeProgram(prog *ast.Program) *ast.Program {
	if opt.Level <= 0 || prog == nil {
		return prog
	}

	newStmts := opt.optimizeStatements(prog.Pernyataan)
	prog.Pernyataan = newStmts
	return prog
}

func (opt *Optimizer) optimizeStatements(stmts []ast.Statement) []ast.Statement {
	var result []ast.Statement

	for _, stmt := range stmts {
		optStmt := opt.optimizeStatement(stmt)
		if optStmt == nil {
			continue
		}

		result = append(result, optStmt)

		// Pada Level >= 2: Eliminasi kode tidak terjangkau (Dead Code Elimination)
		if opt.Level >= 2 {
			switch optStmt.(type) {
			case *ast.ReturnStmt, *ast.ThrowStmt, *ast.BreakStmt, *ast.ContinueStmt:
				// Pernyataan setelah pemutus alur diabaikan
				return result
			}
		}
	}

	return result
}

func (opt *Optimizer) optimizeStatement(stmt ast.Statement) ast.Statement {
	if stmt == nil {
		return nil
	}

	switch s := stmt.(type) {
	case *ast.VarDecl:
		if s.Value != nil {
			s.Value = opt.OptimizeExpr(s.Value)
		}
		return s

	case *ast.ConstDecl:
		if s.Value != nil {
			s.Value = opt.OptimizeExpr(s.Value)
		}
		return s

	case *ast.ExprStmt:
		s.Expression = opt.OptimizeExpr(s.Expression)
		return s

	case *ast.PrintStmt:
		for i, arg := range s.Arguments {
			s.Arguments[i] = opt.OptimizeExpr(arg)
		}
		return s

	case *ast.ReturnStmt:
		if s.Value != nil {
			s.Value = opt.OptimizeExpr(s.Value)
		}
		return s

	case *ast.ThrowStmt:
		if s.Value != nil {
			s.Value = opt.OptimizeExpr(s.Value)
		}
		return s

	case *ast.BlockStmt:
		s.Statements = opt.optimizeStatements(s.Statements)
		return s

	case *ast.FunctionDecl:
		if s.Body != nil {
			s.Body.Statements = opt.optimizeStatements(s.Body.Statements)
		}
		return s

	case *ast.IfStmt:
		s.Condition = opt.OptimizeExpr(s.Condition)
		if s.Consequence != nil {
			s.Consequence.Statements = opt.optimizeStatements(s.Consequence.Statements)
		}
		for _, elif := range s.ElseIfs {
			elif.Condition = opt.OptimizeExpr(elif.Condition)
			if elif.Conseq != nil {
				elif.Conseq.Statements = opt.optimizeStatements(elif.Conseq.Statements)
			}
		}
		if s.Alternative != nil {
			s.Alternative.Statements = opt.optimizeStatements(s.Alternative.Statements)
		}

		// Optimasi cabang konstan jika Level >= 2
		if opt.Level >= 2 {
			if bConst, ok := s.Condition.(*ast.BooleanLiteral); ok {
				if bConst.Value {
					// Selalu benar -> ganti ke blok consequence
					return s.Consequence
				} else if s.Alternative != nil {
					// Selalu salah dan ada alternatif -> ganti ke blok alternative
					return s.Alternative
				} else {
					// Selalu salah tanpa alternatif -> hapus seluruh pernyataan if
					return nil
				}
			}
		}
		return s

	case *ast.WhileStmt:
		s.Condition = opt.OptimizeExpr(s.Condition)
		if s.Body != nil {
			s.Body.Statements = opt.optimizeStatements(s.Body.Statements)
		}
		if opt.Level >= 2 {
			if bConst, ok := s.Condition.(*ast.BooleanLiteral); ok && !bConst.Value {
				// While false tidak pernah dijalankan
				return nil
			}
		}
		return s

	case *ast.ForStmt:
		if s.Iterable != nil {
			s.Iterable = opt.OptimizeExpr(s.Iterable)
		}
		if s.Body != nil {
			s.Body.Statements = opt.optimizeStatements(s.Body.Statements)
		}
		return s

	case *ast.TryCatchStmt:
		if s.TryBlock != nil {
			s.TryBlock.Statements = opt.optimizeStatements(s.TryBlock.Statements)
		}
		if s.CatchBlock != nil {
			s.CatchBlock.Statements = opt.optimizeStatements(s.CatchBlock.Statements)
		}
		if s.FinallyBlock != nil {
			s.FinallyBlock.Statements = opt.optimizeStatements(s.FinallyBlock.Statements)
		}
		return s

	case *ast.ClassDecl:
		if s.Constructor != nil && s.Constructor.Body != nil {
			s.Constructor.Body.Statements = opt.optimizeStatements(s.Constructor.Body.Statements)
		}
		for _, m := range s.Methods {
			if m.Body != nil {
				m.Body.Statements = opt.optimizeStatements(m.Body.Statements)
			}
		}
		return s

	default:
		return stmt
	}
}

// OptimizeExpr melakukan Constant Folding rekursif pada ekspresi AST.
func (opt *Optimizer) OptimizeExpr(expr ast.Expression) ast.Expression {
	if expr == nil {
		return nil
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		e.Left = opt.OptimizeExpr(e.Left)
		e.Right = opt.OptimizeExpr(e.Right)
		return opt.foldBinaryExpr(e)

	case *ast.UnaryExpr:
		e.Right = opt.OptimizeExpr(e.Right)
		return opt.foldUnaryExpr(e)

	case *ast.CallExpr:
		e.Function = opt.OptimizeExpr(e.Function)
		for i, arg := range e.Arguments {
			e.Arguments[i] = opt.OptimizeExpr(arg)
		}
		return e

	case *ast.AssignExpr:
		e.Left = opt.OptimizeExpr(e.Left)
		e.Value = opt.OptimizeExpr(e.Value)
		return e

	case *ast.ArrayLiteral:
		for i, elem := range e.Elements {
			e.Elements[i] = opt.OptimizeExpr(elem)
		}
		return e

	case *ast.MapLiteral:
		for i, p := range e.Pairs {
			e.Pairs[i].Key = opt.OptimizeExpr(p.Key)
			e.Pairs[i].Value = opt.OptimizeExpr(p.Value)
		}
		return e

	default:
		return expr
	}
}

func (opt *Optimizer) foldBinaryExpr(b *ast.BinaryExpr) ast.Expression {
	// 1. Operasi Bilangan Bulat (Integer + Integer)
	if leftInt, ok1 := b.Left.(*ast.IntegerLiteral); ok1 {
		if rightInt, ok2 := b.Right.(*ast.IntegerLiteral); ok2 {
			l := leftInt.Value
			r := rightInt.Value
			tok := b.Left.Posisi()

			switch b.Operator {
			case "+":
				return &ast.IntegerLiteral{Value: l + r, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(l + r)}}
			case "-":
				return &ast.IntegerLiteral{Value: l - r, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(l - r)}}
			case "*":
				return &ast.IntegerLiteral{Value: l * r, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(l * r)}}
			case "/":
				if r != 0 {
					return &ast.IntegerLiteral{Value: l / r, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(l / r)}}
				}
			case "%":
				if r != 0 {
					return &ast.IntegerLiteral{Value: l % r, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(l % r)}}
				}
			case "==":
				return &ast.BooleanLiteral{Value: l == r, Token: token.Token{Position: tok}}
			case "!=":
				return &ast.BooleanLiteral{Value: l != r, Token: token.Token{Position: tok}}
			case "<":
				return &ast.BooleanLiteral{Value: l < r, Token: token.Token{Position: tok}}
			case "<=":
				return &ast.BooleanLiteral{Value: l <= r, Token: token.Token{Position: tok}}
			case ">":
				return &ast.BooleanLiteral{Value: l > r, Token: token.Token{Position: tok}}
			case ">=":
				return &ast.BooleanLiteral{Value: l >= r, Token: token.Token{Position: tok}}
			}
		}
	}

	// 2. Operasi Teks (String Concat & Kesetaraan)
	if leftStr, ok1 := b.Left.(*ast.StringLiteral); ok1 {
		if rightStr, ok2 := b.Right.(*ast.StringLiteral); ok2 {
			tok := b.Left.Posisi()
			switch b.Operator {
			case "+":
				concatenated := leftStr.Value + rightStr.Value
				return &ast.StringLiteral{Value: concatenated, Token: token.Token{Position: tok, Lexeme: `"` + concatenated + `"`}}
			case "==":
				return &ast.BooleanLiteral{Value: leftStr.Value == rightStr.Value, Token: token.Token{Position: tok}}
			case "!=":
				return &ast.BooleanLiteral{Value: leftStr.Value != rightStr.Value, Token: token.Token{Position: tok}}
			}
		}
	}

	// 3. Operasi Logika (Boolean && / ||)
	if leftBool, ok1 := b.Left.(*ast.BooleanLiteral); ok1 {
		if rightBool, ok2 := b.Right.(*ast.BooleanLiteral); ok2 {
			tok := b.Left.Posisi()
			switch b.Operator {
			case "&&":
				return &ast.BooleanLiteral{Value: leftBool.Value && rightBool.Value, Token: token.Token{Position: tok}}
			case "||":
				return &ast.BooleanLiteral{Value: leftBool.Value || rightBool.Value, Token: token.Token{Position: tok}}
			case "==":
				return &ast.BooleanLiteral{Value: leftBool.Value == rightBool.Value, Token: token.Token{Position: tok}}
			case "!=":
				return &ast.BooleanLiteral{Value: leftBool.Value != rightBool.Value, Token: token.Token{Position: tok}}
			}
		}
	}

	return b
}

func (opt *Optimizer) foldUnaryExpr(u *ast.UnaryExpr) ast.Expression {
	tok := u.Posisi()
	if intLit, ok := u.Right.(*ast.IntegerLiteral); ok && u.Operator == "-" {
		return &ast.IntegerLiteral{Value: -intLit.Value, Token: token.Token{Position: tok, Lexeme: fmt.Sprint(-intLit.Value)}}
	}
	if boolLit, ok := u.Right.(*ast.BooleanLiteral); ok && u.Operator == "!" {
		return &ast.BooleanLiteral{Value: !boolLit.Value, Token: token.Token{Position: tok}}
	}
	return u
}

