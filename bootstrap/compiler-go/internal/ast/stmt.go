package ast

import (
	"strings"

	"garudaku/bootstrap/internal/token"
)

// TypeAnnotation merepresentasikan anotasi tipe data (contoh: Bilangan, Teks?, Daftar<Teks>).
type TypeAnnotation struct {
	Token    token.Token
	Name     string
	Nullable bool
	Generics []*TypeAnnotation
}

func (t *TypeAnnotation) Posisi() token.Position { return t.Token.Position }
func (t *TypeAnnotation) String() string {
	res := t.Name
	if len(t.Generics) > 0 {
		var gNames []string
		for _, g := range t.Generics {
			gNames = append(gNames, g.String())
		}
		res += "<" + strings.Join(gNames, ", ") + ">"
	}
	if t.Nullable {
		res += "?"
	}
	return res
}

// BlockStmt merepresentasikan sekumpulan pernyataan di dalam kurung kurawal { }.
type BlockStmt struct {
	Token      token.Token // '{'
	Statements []Statement
}

func (b *BlockStmt) Posisi() token.Position { return b.Token.Position }
func (b *BlockStmt) String() string {
	var sb strings.Builder
	sb.WriteString("{\n")
	for _, s := range b.Statements {
		sb.WriteString("  " + s.String() + "\n")
	}
	sb.WriteString("}")
	return sb.String()
}
func (b *BlockStmt) statementNode() {}

// VarDecl merepresentasikan deklarasi variabel: tetapkan x: Bilangan = 10.
type VarDecl struct {
	Token token.Token // 'tetapkan'
	Name  *Identifier
	Type  *TypeAnnotation // Opsional (nil jika inferensi tipe)
	Value Expression      // Nilai awal ekspresi
}

func (v *VarDecl) Posisi() token.Position { return v.Token.Position }
func (v *VarDecl) String() string {
	res := "tetapkan " + v.Name.String()
	if v.Type != nil {
		res += ": " + v.Type.String()
	}
	if v.Value != nil {
		res += " = " + v.Value.String()
	}
	return res
}
func (v *VarDecl) statementNode()   {}
func (v *VarDecl) declarationNode() {}

// ConstDecl merepresentasikan deklarasi nilai konstan: konstan PI: Desimal = 3.14.
type ConstDecl struct {
	Token token.Token // 'konstan'
	Name  *Identifier
	Type  *TypeAnnotation
	Value Expression
}

func (c *ConstDecl) Posisi() token.Position { return c.Token.Position }
func (c *ConstDecl) String() string {
	res := "konstan " + c.Name.String()
	if c.Type != nil {
		res += ": " + c.Type.String()
	}
	res += " = " + c.Value.String()
	return res
}
func (c *ConstDecl) statementNode()   {}
func (c *ConstDecl) declarationNode() {}

// Parameter merepresentasikan parameter fungsi (nama: Tipe).
type Parameter struct {
	Token token.Token
	Name  *Identifier
	Type  *TypeAnnotation
}

func (p *Parameter) Posisi() token.Position { return p.Token.Position }
func (p *Parameter) String() string {
	return p.Name.String() + ": " + p.Type.String()
}

// FunctionDecl merepresentasikan deklarasi fungsi: fungsi sapa(nama: Teks): Teks { }.
type FunctionDecl struct {
	Token      token.Token // 'fungsi'
	Name       *Identifier
	Parameters []*Parameter
	ReturnType *TypeAnnotation // Opsional (nil = Kosong)
	Body       *BlockStmt
}

func (f *FunctionDecl) Posisi() token.Position { return f.Token.Position }
func (f *FunctionDecl) String() string {
	var params []string
	for _, p := range f.Parameters {
		params = append(params, p.String())
	}
	res := "fungsi " + f.Name.String() + "(" + strings.Join(params, ", ") + ")"
	if f.ReturnType != nil {
		res += ": " + f.ReturnType.String()
	}
	res += " " + f.Body.String()
	return res
}
func (f *FunctionDecl) statementNode()   {}
func (f *FunctionDecl) declarationNode() {}

// ElseIfClause merepresentasikan cabang 'atau_jika'.
type ElseIfClause struct {
	Token     token.Token // 'atau_jika'
	Condition Expression
	Conseq    *BlockStmt
}

// IfStmt merepresentasikan percabangan jika ... atau_jika ... selain ...
type IfStmt struct {
	Token       token.Token // 'jika'
	Condition   Expression
	Consequence *BlockStmt
	ElseIfs     []*ElseIfClause
	Alternative *BlockStmt // Cabang 'selain'
}

func (i *IfStmt) Posisi() token.Position { return i.Token.Position }
func (i *IfStmt) String() string {
	res := "jika " + i.Condition.String() + " " + i.Consequence.String()
	for _, ei := range i.ElseIfs {
		res += " atau_jika " + ei.Condition.String() + " " + ei.Conseq.String()
	}
	if i.Alternative != nil {
		res += " selain " + i.Alternative.String()
	}
	return res
}
func (i *IfStmt) statementNode() {}

// WhileStmt merepresentasikan perulangan bersyarat: selama kondisi { }.
type WhileStmt struct {
	Token     token.Token // 'selama'
	Condition Expression
	Body      *BlockStmt
}

func (w *WhileStmt) Posisi() token.Position { return w.Token.Position }
func (w *WhileStmt) String() string {
	return "selama " + w.Condition.String() + " " + w.Body.String()
}
func (w *WhileStmt) statementNode() {}

// ForStmt merepresentasikan perulangan untuk i di 1..10 { }.
type ForStmt struct {
	Token    token.Token // 'untuk'
	Variable *Identifier
	Iterable Expression // RangeExpr atau koleksi
	Body     *BlockStmt
}

func (fs *ForStmt) Posisi() token.Position { return fs.Token.Position }
func (fs *ForStmt) String() string {
	return "untuk " + fs.Variable.String() + " di " + fs.Iterable.String() + " " + fs.Body.String()
}
func (fs *ForStmt) statementNode() {}

// ReturnStmt merepresentasikan pernyataan kembalikan nilai.
type ReturnStmt struct {
	Token token.Token // 'kembalikan'
	Value Expression  // Nilai kembalian opsional
}

func (r *ReturnStmt) Posisi() token.Position { return r.Token.Position }
func (r *ReturnStmt) String() string {
	if r.Value != nil {
		return "kembalikan " + r.Value.String()
	}
	return "kembalikan"
}
func (r *ReturnStmt) statementNode() {}

// BreakStmt merepresentasikan pernyataan berhenti.
type BreakStmt struct {
	Token token.Token
}

func (b *BreakStmt) Posisi() token.Position { return b.Token.Position }
func (b *BreakStmt) String() string         { return "berhenti" }
func (b *BreakStmt) statementNode()         {}

// ContinueStmt merepresentasikan pernyataan lanjutkan.
type ContinueStmt struct {
	Token token.Token
}

func (c *ContinueStmt) Posisi() token.Position { return c.Token.Position }
func (c *ContinueStmt) String() string         { return "lanjutkan" }
func (c *ContinueStmt) statementNode()         {}

// PrintStmt merepresentasikan perintah tampilkan(argumen...).
type PrintStmt struct {
	Token     token.Token // 'tampilkan'
	Arguments []Expression
}

func (p *PrintStmt) Posisi() token.Position { return p.Token.Position }
func (p *PrintStmt) String() string {
	var args []string
	for _, a := range p.Arguments {
		args = append(args, a.String())
	}
	return "tampilkan(" + strings.Join(args, ", ") + ")"
}
func (p *PrintStmt) statementNode() {}

// ExprStmt merepresentasikan ekspresi yang dievaluasi sebagai pernyataan mandiri.
type ExprStmt struct {
	Expression Expression
}

func (es *ExprStmt) Posisi() token.Position { return es.Expression.Posisi() }
func (es *ExprStmt) String() string         { return es.Expression.String() }
func (es *ExprStmt) statementNode()         {}

// ImportDecl merepresentasikan pernyataan impor modul: gunakan matematika.
type ImportDecl struct {
	Token  token.Token // 'gunakan'
	Module *Identifier
}

func (id *ImportDecl) Posisi() token.Position { return id.Token.Position }
func (id *ImportDecl) String() string         { return "gunakan " + id.Module.String() }
func (id *ImportDecl) statementNode()         {}
func (id *ImportDecl) declarationNode()       {}

// ConstructorDecl merepresentasikan konstruktor kelas: bangun(argumen) { ... }
type ConstructorDecl struct {
	Token      token.Token // 'bangun'
	Parameters []*Parameter
	Body       *BlockStmt
}

func (cd *ConstructorDecl) Posisi() token.Position { return cd.Token.Position }
func (cd *ConstructorDecl) String() string {
	var params []string
	for _, p := range cd.Parameters {
		params = append(params, p.String())
	}
	return "bangun(" + strings.Join(params, ", ") + ") " + cd.Body.String()
}

// ClassDecl merepresentasikan deklarasi kelas:
// kelas Nama {
//     tetapkan properti: Tipe
//     bangun(...) { ... }
//     fungsi metode(...) { ... }
// }
type ClassDecl struct {
	Token       token.Token // 'kelas'
	Name        *Identifier
	Constructor *ConstructorDecl
	Fields      []*VarDecl
	Methods     []*FunctionDecl
}

func (c *ClassDecl) Posisi() token.Position { return c.Token.Position }
func (c *ClassDecl) String() string {
	return "kelas " + c.Name.String() + " { ... }"
}
func (c *ClassDecl) statementNode()   {}
func (c *ClassDecl) declarationNode() {}

// TryCatchStmt merepresentasikan penanganan eksepsi coba ... tangkap ... akhirnya.
type TryCatchStmt struct {
	Token        token.Token // 'coba'
	TryBlock     *BlockStmt
	CatchVar     *Identifier // variabel penampung galat (opsional)
	CatchBlock   *BlockStmt
	FinallyBlock *BlockStmt // opsional (nil jika tidak ada)
}

func (tc *TryCatchStmt) Posisi() token.Position { return tc.Token.Position }
func (tc *TryCatchStmt) String() string {
	res := "coba " + tc.TryBlock.String()
	if tc.CatchBlock != nil {
		if tc.CatchVar != nil {
			res += " tangkap (" + tc.CatchVar.String() + ") " + tc.CatchBlock.String()
		} else {
			res += " tangkap " + tc.CatchBlock.String()
		}
	}
	if tc.FinallyBlock != nil {
		res += " akhirnya " + tc.FinallyBlock.String()
	}
	return res
}
func (tc *TryCatchStmt) statementNode() {}

// ThrowStmt merepresentasikan pelemparan eksepsi: lempar <ekspresi>.
type ThrowStmt struct {
	Token token.Token // 'lempar'
	Value Expression
}

func (ts *ThrowStmt) Posisi() token.Position { return ts.Token.Position }
func (ts *ThrowStmt) String() string         { return "lempar " + ts.Value.String() }
func (ts *ThrowStmt) statementNode()         {}

// GoStmt merepresentasikan eksekusi konkurensi mandiri ringan: jalankan <ekspresi_panggilan>.
type GoStmt struct {
	Token token.Token // 'jalankan'
	Call  Expression
}

func (gs *GoStmt) Posisi() token.Position { return gs.Token.Position }
func (gs *GoStmt) String() string         { return "jalankan " + gs.Call.String() }
func (gs *GoStmt) statementNode()         {}

// TundaStmt merepresentasikan pernyataan tunda (defer): tunda <panggilan_ekspresi>.
type TundaStmt struct {
	Token token.Token // 'tunda'
	Call  Expression
}

func (ts *TundaStmt) Posisi() token.Position { return ts.Token.Position }
func (ts *TundaStmt) String() string         { return "tunda " + ts.Call.String() }
func (ts *TundaStmt) statementNode()         {}

// PilihanDecl merepresentasikan deklarasi enum: pilihan Nama { Varian1, Varian2, ... }
type PilihanDecl struct {
	Token    token.Token // 'pilihan'
	Name     *Identifier
	Variants []*Identifier
}

func (pd *PilihanDecl) Posisi() token.Position { return pd.Token.Position }
func (pd *PilihanDecl) String() string         { return "pilihan " + pd.Name.String() + " { ... }" }
func (pd *PilihanDecl) statementNode()         {}
func (pd *PilihanDecl) declarationNode()       {}

// CocokkanCase merepresentasikan satu cabang kasus: dengan Nilai => { ... }
type CocokkanCase struct {
	Pattern Expression
	Body    Statement
}

// CocokkanStmt merepresentasikan struktur pattern matching: cocokkan target { dengan v1 => ... selain => ... }
type CocokkanStmt struct {
	Token   token.Token // 'cocokkan'
	Target  Expression
	Cases   []*CocokkanCase
	Default Statement // opsional (nil jika tidak ada)
}

func (cs *CocokkanStmt) Posisi() token.Position { return cs.Token.Position }
func (cs *CocokkanStmt) String() string         { return "cocokkan " + cs.Target.String() + " { ... }" }
func (cs *CocokkanStmt) statementNode()         {}

// DestructureArrayStmt merepresentasikan tetapkan [a, b, c] = expr
type DestructureArrayStmt struct {
	Token token.Token // 'tetapkan'
	Names []*Identifier
	Value Expression
}

func (das *DestructureArrayStmt) Posisi() token.Position { return das.Token.Position }
func (das *DestructureArrayStmt) String() string         { return "tetapkan [...] = " + das.Value.String() }
func (das *DestructureArrayStmt) statementNode()         {}
func (das *DestructureArrayStmt) declarationNode()       {}

// DestructureMapStmt merepresentasikan tetapkan { x, y } = expr
type DestructureMapStmt struct {
	Token token.Token // 'tetapkan'
	Names []*Identifier
	Value Expression
}

func (dms *DestructureMapStmt) Posisi() token.Position { return dms.Token.Position }
func (dms *DestructureMapStmt) String() string         { return "tetapkan {...} = " + dms.Value.String() }
func (dms *DestructureMapStmt) statementNode()         {}
func (dms *DestructureMapStmt) declarationNode()       {}



