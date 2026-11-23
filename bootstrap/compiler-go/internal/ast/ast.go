package ast

import (
	"garudaku/bootstrap/internal/token"
)

// Node adalah antarmuka dasar untuk semua simpul dalam pohon sintaksis abstrak (AST).
type Node interface {
	Posisi() token.Position
	String() string
}

// Statement adalah antarmuka untuk simpul pernyataan (tidak menghasilkan nilai langsung).
type Statement interface {
	Node
	statementNode()
}

// Expression adalah antarmuka untuk simpul ekspresi (menghasilkan nilai).
type Expression interface {
	Node
	expressionNode()
}

// Declaration adalah antarmuka untuk simpul deklarasi (variabel, fungsi, kelas).
type Declaration interface {
	Statement
	declarationNode()
}

// Program adalah simpul akar yang merepresentasikan seluruh berkas kode Garudaku.
type Program struct {
	Pernyataan []Statement
}

func (p *Program) Posisi() token.Position {
	if len(p.Pernyataan) > 0 {
		return p.Pernyataan[0].Posisi()
	}
	return token.Position{}
}

func (p *Program) String() string {
	var s string
	for _, stmt := range p.Pernyataan {
		s += stmt.String() + "\n"
	}
	return s
}

