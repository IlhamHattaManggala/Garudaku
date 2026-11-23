package ir

import (
	"fmt"
	"strings"

	"garudaku/bootstrap/internal/ast"
)

// Generator menerjemahkan AST menjadi urutan instruksi Intermediate Representation.
type Generator struct {
	instructions []Instruction
	tempCount    int
	labelCount   int
}

// NewGenerator membuat instance IR Generator baru.
func NewGenerator() *Generator {
	return &Generator{
		instructions: make([]Instruction, 0),
	}
}

func (g *Generator) newTemp() string {
	g.tempCount++
	return fmt.Sprintf("t%d", g.tempCount)
}

func (g *Generator) newLabel() string {
	g.labelCount++
	return fmt.Sprintf("L%d", g.labelCount)
}

func (g *Generator) emit(op OpCode, dest, src1, src2 string) {
	g.instructions = append(g.instructions, Instruction{
		Op:   op,
		Dest: dest,
		Src1: src1,
		Src2: src2,
	})
}

// Generate menerjemahkan seluruh program AST menjadi daftar instruksi IR.
func (g *Generator) Generate(program *ast.Program) []Instruction {
	for _, stmt := range program.Pernyataan {
		g.generateStatement(stmt)
	}
	return g.instructions
}

func (g *Generator) generateStatement(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.VarDecl:
		if s.Value != nil {
			valReg := g.generateExpression(s.Value)
			g.emit(OpAssign, s.Name.Value, valReg, "")
		}

	case *ast.ConstDecl:
		valReg := g.generateExpression(s.Value)
		g.emit(OpAssign, s.Name.Value, valReg, "")

	case *ast.FunctionDecl:
		fnLabel := fmt.Sprintf("fn_%s", s.Name.Value)
		g.emit(OpLabel, fnLabel, "", "")
		for _, p := range s.Parameters {
			g.emit(OpAssign, p.Name.Value, "arg_"+p.Name.Value, "")
		}
		for _, bStmt := range s.Body.Statements {
			g.generateStatement(bStmt)
		}
		g.emit(OpReturn, "", "", "")

	case *ast.IfStmt:
		condReg := g.generateExpression(s.Condition)
		elseLabel := g.newLabel()
		endLabel := g.newLabel()

		g.emit(OpJumpIfFalse, elseLabel, condReg, "")

		for _, cStmt := range s.Consequence.Statements {
			g.generateStatement(cStmt)
		}
		g.emit(OpJump, endLabel, "", "")

		g.emit(OpLabel, elseLabel, "", "")
		if s.Alternative != nil {
			for _, aStmt := range s.Alternative.Statements {
				g.generateStatement(aStmt)
			}
		}
		g.emit(OpLabel, endLabel, "", "")

	case *ast.WhileStmt:
		loopLabel := g.newLabel()
		endLabel := g.newLabel()

		g.emit(OpLabel, loopLabel, "", "")
		condReg := g.generateExpression(wCondition(s))
		g.emit(OpJumpIfFalse, endLabel, condReg, "")

		for _, bStmt := range s.Body.Statements {
			g.generateStatement(bStmt)
		}
		g.emit(OpJump, loopLabel, "", "")
		g.emit(OpLabel, endLabel, "", "")

	case *ast.ReturnStmt:
		var reg string
		if s.Value != nil {
			reg = g.generateExpression(s.Value)
		}
		g.emit(OpReturn, "", reg, "")

	case *ast.PrintStmt:
		for _, arg := range s.Arguments {
			argReg := g.generateExpression(arg)
			g.emit(OpPrint, "", argReg, "")
		}

	case *ast.ExprStmt:
		g.generateExpression(s.Expression)
	}
}

func wCondition(w *ast.WhileStmt) ast.Expression {
	return w.Condition
}

func (g *Generator) generateExpression(expr ast.Expression) string {
	if expr == nil {
		return ""
	}

	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		t := g.newTemp()
		g.emit(OpConst, t, fmt.Sprintf("%d", e.Value), "")
		return t

	case *ast.FloatLiteral:
		t := g.newTemp()
		g.emit(OpConst, t, fmt.Sprintf("%g", e.Value), "")
		return t

	case *ast.StringLiteral:
		t := g.newTemp()
		g.emit(OpConst, t, fmt.Sprintf("%q", e.Value), "")
		return t

	case *ast.BooleanLiteral:
		t := g.newTemp()
		if e.Value {
			g.emit(OpConst, t, "benar", "")
		} else {
			g.emit(OpConst, t, "salah", "")
		}
		return t

	case *ast.Identifier:
		return e.Value

	case *ast.UnaryExpr:
		rightReg := g.generateExpression(e.Right)
		t := g.newTemp()
		if e.Operator == "-" {
			g.emit(OpNeg, t, rightReg, "")
		} else if e.Operator == "!" {
			g.emit(OpNot, t, rightReg, "")
		}
		return t

	case *ast.BinaryExpr:
		leftReg := g.generateExpression(e.Left)
		rightReg := g.generateExpression(e.Right)
		t := g.newTemp()

		switch e.Operator {
		case "+":
			g.emit(OpAdd, t, leftReg, rightReg)
		case "-":
			g.emit(OpSub, t, leftReg, rightReg)
		case "*":
			g.emit(OpMul, t, leftReg, rightReg)
		case "/":
			g.emit(OpDiv, t, leftReg, rightReg)
		case "%":
			g.emit(OpMod, t, leftReg, rightReg)
		case "==":
			g.emit(OpEq, t, leftReg, rightReg)
		case "!=":
			g.emit(OpNeq, t, leftReg, rightReg)
		case "<":
			g.emit(OpLt, t, leftReg, rightReg)
		case "<=":
			g.emit(OpLte, t, leftReg, rightReg)
		case ">":
			g.emit(OpGt, t, leftReg, rightReg)
		case ">=":
			g.emit(OpGte, t, leftReg, rightReg)
		}
		return t

	case *ast.AssignExpr:
		valReg := g.generateExpression(e.Value)
		if ident, ok := e.Left.(*ast.Identifier); ok {
			g.emit(OpAssign, ident.Value, valReg, "")
			return ident.Value
		}

	case *ast.CallExpr:
		for _, arg := range e.Arguments {
			argReg := g.generateExpression(arg)
			g.emit(OpParam, "", argReg, "")
		}
		t := g.newTemp()
		fnName := "fn"
		if ident, ok := e.Function.(*ast.Identifier); ok {
			fnName = ident.Value
		}
		g.emit(OpCall, t, fnName, fmt.Sprintf("%d", len(e.Arguments)))
		return t
	}

	return ""
}

// FormatIR memformat daftar instruksi IR menjadi teks representasi perantara.
func FormatIR(instructions []Instruction) string {
	var sb strings.Builder
	for _, inst := range instructions {
		sb.WriteString(inst.String())
		sb.WriteString("\n")
	}
	return sb.String()
}

