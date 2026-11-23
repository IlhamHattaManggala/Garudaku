package semantic

import (
	"garudaku/bootstrap/internal/token"
	"garudaku/bootstrap/internal/types"
)

// SymbolKind mengidentifikasi jenis entitas simbol.
type SymbolKind int

const (
	SymbolVar SymbolKind = iota
	SymbolConst
	SymbolFunc
	SymbolParam
	SymbolClass
)

func (k SymbolKind) String() string {
	switch k {
	case SymbolVar:
		return "variabel"
	case SymbolConst:
		return "konstanta"
	case SymbolFunc:
		return "fungsi"
	case SymbolParam:
		return "parameter"
	case SymbolClass:
		return "kelas"
	default:
		return "simbol"
	}
}

// Symbol merepresentasikan sebuah deklarasi dalam tabel simbol.
type Symbol struct {
	Name       string
	Kind       SymbolKind
	Type       types.Type
	Position   token.Position
	IsConstant bool
}

// Scope mengelola hierarki lingkup leksikal (global, fungsi, blok).
type Scope struct {
	Parent  *Scope
	symbols map[string]*Symbol
}

// NewScope membuat instance Scope baru dengan induk opsional.
func NewScope(parent *Scope) *Scope {
	return &Scope{
		Parent:  parent,
		symbols: make(map[string]*Symbol),
	}
}

// Define mendaftarkan simbol ke dalam cakupan saat ini.
// Mengembalikan false jika simbol sudah dideklarasikan dalam cakupan lokal yang sama.
func (s *Scope) Define(sym *Symbol) bool {
	if _, exists := s.symbols[sym.Name]; exists {
		return false
	}
	s.symbols[sym.Name] = sym
	return true
}

// Lookup mencari simbol di cakupan saat ini dan naik ke cakupan induk jika tidak ditemukan.
func (s *Scope) Lookup(name string) (*Symbol, *Scope) {
	if sym, ok := s.symbols[name]; ok {
		return sym, s
	}
	if s.Parent != nil {
		return s.Parent.Lookup(name)
	}
	return nil, nil
}

// LookupLocal hanya mencari simbol dalam cakupan lokal saat ini.
func (s *Scope) LookupLocal(name string) *Symbol {
	return s.symbols[name]
}

// IsRoot memeriksa apakah ini adalah lingkup global tingkat teratas.
func (s *Scope) IsRoot() bool {
	return s.Parent == nil
}

