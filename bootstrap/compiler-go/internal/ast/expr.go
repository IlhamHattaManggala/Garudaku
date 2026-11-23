package ast

import (
	"fmt"
	"strings"

	"garudaku/bootstrap/internal/token"
)

// Identifier merepresentasikan pengenal (nama variabel, fungsi, tipe).
type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) Posisi() token.Position { return i.Token.Position }
func (i *Identifier) String() string         { return i.Value }
func (i *Identifier) expressionNode()        {}

// IntegerLiteral merepresentasikan konstanta bilangan bulat.
type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) Posisi() token.Position { return il.Token.Position }
func (il *IntegerLiteral) String() string         { return il.Token.Lexeme }
func (il *IntegerLiteral) expressionNode()        {}

// FloatLiteral merepresentasikan konstanta bilangan desimal.
type FloatLiteral struct {
	Token token.Token
	Value float64
}

func (fl *FloatLiteral) Posisi() token.Position { return fl.Token.Position }
func (fl *FloatLiteral) String() string         { return fl.Token.Lexeme }
func (fl *FloatLiteral) expressionNode()        {}

// StringLiteral merepresentasikan literal teks.
type StringLiteral struct {
	Token token.Token
	Value string
}

func (sl *StringLiteral) Posisi() token.Position { return sl.Token.Position }
func (sl *StringLiteral) String() string         { return `"` + sl.Value + `"` }
func (sl *StringLiteral) expressionNode()        {}

// CharLiteral merepresentasikan literal karakter.
type CharLiteral struct {
	Token token.Token
	Value rune
}

func (cl *CharLiteral) Posisi() token.Position { return cl.Token.Position }
func (cl *CharLiteral) String() string         { return fmt.Sprintf("'%c'", cl.Value) }
func (cl *CharLiteral) expressionNode()        {}

// BooleanLiteral merepresentasikan nilai logika benar / salah.
type BooleanLiteral struct {
	Token token.Token
	Value bool
}

func (bl *BooleanLiteral) Posisi() token.Position { return bl.Token.Position }
func (bl *BooleanLiteral) String() string         { return bl.Token.Lexeme }
func (bl *BooleanLiteral) expressionNode()        {}

// NullLiteral merepresentasikan ketiadaan nilai (kosong).
type NullLiteral struct {
	Token token.Token
}

func (nl *NullLiteral) Posisi() token.Position { return nl.Token.Position }
func (nl *NullLiteral) String() string         { return "kosong" }
func (nl *NullLiteral) expressionNode()        {}

// UnaryExpr merepresentasikan ekspresi operator satu operan (!x, -y, +z).
type UnaryExpr struct {
	Token    token.Token
	Operator string
	Right    Expression
}

func (ue *UnaryExpr) Posisi() token.Position { return ue.Token.Position }
func (ue *UnaryExpr) String() string         { return "(" + ue.Operator + ue.Right.String() + ")" }
func (ue *UnaryExpr) expressionNode()        {}

// BinaryExpr merepresentasikan ekspresi operator dua operan (a + b, x == y).
type BinaryExpr struct {
	Token    token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (be *BinaryExpr) Posisi() token.Position { return be.Token.Position }
func (be *BinaryExpr) String() string {
	return "(" + be.Left.String() + " " + be.Operator + " " + be.Right.String() + ")"
}
func (be *BinaryExpr) expressionNode() {}

// CallExpr merepresentasikan pemanggilan fungsi sapa(a, b).
type CallExpr struct {
	Token     token.Token // Token kurung buka '(' atau nama fungsi
	Function  Expression  // Identifier atau ekspresi lain
	Arguments []Expression
}

func (ce *CallExpr) Posisi() token.Position { return ce.Token.Position }
func (ce *CallExpr) String() string {
	var args []string
	for _, a := range ce.Arguments {
		args = append(args, a.String())
	}
	return ce.Function.String() + "(" + strings.Join(args, ", ") + ")"
}
func (ce *CallExpr) expressionNode() {}

// IndexExpr merepresentasikan pengindeksan koleksi daftar[i].
type IndexExpr struct {
	Token token.Token // '['
	Left  Expression
	Index Expression
}

func (ie *IndexExpr) Posisi() token.Position { return ie.Token.Position }
func (ie *IndexExpr) String() string {
	return ie.Left.String() + "[" + ie.Index.String() + "]"
}
func (ie *IndexExpr) expressionNode() {}

// AssignExpr merepresentasikan penugasan nilai: target = ekspresi atau target += ekspresi.
type AssignExpr struct {
	Token    token.Token // Token operator (=, +=, -=)
	Left     Expression
	Operator string
	Value    Expression
}

func (ae *AssignExpr) Posisi() token.Position { return ae.Token.Position }
func (ae *AssignExpr) String() string {
	return ae.Left.String() + " " + ae.Operator + " " + ae.Value.String()
}
func (ae *AssignExpr) expressionNode() {}

// RangeExpr merepresentasikan ekspresi rentang bilangan: awal..akhir
type RangeExpr struct {
	Token token.Token // '..'
	Start Expression
	End   Expression
}

func (re *RangeExpr) Posisi() token.Position { return re.Token.Position }
func (re *RangeExpr) String() string {
	return re.Start.String() + ".." + re.End.String()
}
func (re *RangeExpr) expressionNode() {}

// ArrayLiteral merepresentasikan inisialisasi daftar [e1, e2, e3]
type ArrayLiteral struct {
	Token    token.Token // '['
	Elements []Expression
}

func (al *ArrayLiteral) Posisi() token.Position { return al.Token.Position }
func (al *ArrayLiteral) String() string {
	var els []string
	for _, el := range al.Elements {
		els = append(els, el.String())
	}
	return "[" + strings.Join(els, ", ") + "]"
}
func (al *ArrayLiteral) expressionNode() {}

// MemberExpr merepresentasikan pengaksesan anggota modul/objek: objek.anggota atau safe navigation objek?.anggota
type MemberExpr struct {
	Token    token.Token // '.' atau '?.'
	Object   Expression
	Property string
	Safe     bool
}

func (me *MemberExpr) Posisi() token.Position { return me.Token.Position }
func (me *MemberExpr) String() string {
	sep := "."
	if me.Safe {
		sep = "?."
	}
	return me.Object.String() + sep + me.Property
}
func (me *MemberExpr) expressionNode() {}

// MapPair merepresentasikan pasangan kunci dan nilai dalam inisialisasi peta.
type MapPair struct {
	Key   Expression
	Value Expression
}

// MapLiteral merepresentasikan inisialisasi peta {kunci: nilai, ...}
type MapLiteral struct {
	Token token.Token // '{'
	Pairs []MapPair
}

func (ml *MapLiteral) Posisi() token.Position { return ml.Token.Position }
func (ml *MapLiteral) String() string {
	var pairs []string
	for _, p := range ml.Pairs {
		pairs = append(pairs, p.Key.String()+": "+p.Value.String())
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}
func (ml *MapLiteral) expressionNode() {}

// FunctionLiteral merepresentasikan fungsi anonim / ekspresi lambda: fungsi(x, y) { ... }
type FunctionLiteral struct {
	Token      token.Token // 'fungsi'
	Parameters []*Parameter
	ReturnType *TypeAnnotation
	Body       *BlockStmt
}

func (fl *FunctionLiteral) Posisi() token.Position { return fl.Token.Position }
func (fl *FunctionLiteral) String() string {
	var params []string
	for _, p := range fl.Parameters {
		params = append(params, p.String())
	}
	res := "fungsi(" + strings.Join(params, ", ") + ") "
	if fl.ReturnType != nil {
		res += ": " + fl.ReturnType.String() + " "
	}
	res += fl.Body.String()
	return res
}
func (fl *FunctionLiteral) expressionNode() {}






