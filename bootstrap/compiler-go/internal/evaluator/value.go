package evaluator

import (
	"fmt"
	"strings"

	"garudaku/bootstrap/internal/ast"
)

// Value adalah antarmuka untuk semua representasi nilai runtime Garudaku.
type Value interface {
	Type() string
	String() string
}

// BilanganVal merepresentasikan nilai bilangan bulat (int64).
type BilanganVal struct {
	Val int64
}

func (b *BilanganVal) Type() string   { return "Bilangan" }
func (b *BilanganVal) String() string { return fmt.Sprintf("%d", b.Val) }

// DesimalVal merepresentasikan nilai bilangan pecahan (float64).
type DesimalVal struct {
	Val float64
}

func (d *DesimalVal) Type() string   { return "Desimal" }
func (d *DesimalVal) String() string { return fmt.Sprintf("%g", d.Val) }

// TeksVal merepresentasikan nilai teks UTF-8.
type TeksVal struct {
	Val string
}

func (t *TeksVal) Type() string   { return "Teks" }
func (t *TeksVal) String() string { return t.Val }

// KarakterVal merepresentasikan nilai karakter tunggal.
type KarakterVal struct {
	Val rune
}

func (k *KarakterVal) Type() string   { return "Karakter" }
func (k *KarakterVal) String() string { return string(k.Val) }

// LogikaVal merepresentasikan nilai logika benar / salah.
type LogikaVal struct {
	Val bool
}

func (l *LogikaVal) Type() string { return "Logika" }
func (l *LogikaVal) String() string {
	if l.Val {
		return "benar"
	}
	return "salah"
}

// KosongVal merepresentasikan ketiadaan nilai (kosong).
type KosongVal struct{}

func (k *KosongVal) Type() string   { return "Kosong" }
func (k *KosongVal) String() string { return "kosong" }

// DaftarVal merepresentasikan koleksi array dinamis runtime.
type DaftarVal struct {
	Elements []Value
}

func (d *DaftarVal) Type() string { return "Daftar" }
func (d *DaftarVal) String() string {
	var els []string
	for _, el := range d.Elements {
		els = append(els, el.String())
	}
	return "[" + strings.Join(els, ", ") + "]"
}

// FungsiVal merepresentasikan fungsi yang dapat dipanggil saat runtime.
type FungsiVal struct {
	Name       string
	Parameters []*ast.Parameter
	Body       *ast.BlockStmt
	Env        *Environment
}

func (f *FungsiVal) Type() string { return "Fungsi" }
func (f *FungsiVal) String() string {
	return fmt.Sprintf("<fungsi %s>", f.Name)
}

// ReturnValue membungkus nilai kembalian untuk unwinding stack pemanggilan fungsi.
type ReturnValue struct {
	Value Value
}

func (r *ReturnValue) Type() string   { return "ReturnValue" }
func (r *ReturnValue) String() string { return r.Value.String() }

// Sinyal kontrol perulangan
type BreakSignal struct{}

func (b *BreakSignal) Type() string   { return "Break" }
func (b *BreakSignal) String() string { return "berhenti" }

type ContinueSignal struct{}

func (c *ContinueSignal) Type() string   { return "Continue" }
func (c *ContinueSignal) String() string { return "lanjutkan" }

// ModulVal merepresentasikan modul pustaka standar dalam runtime
type ModulVal struct {
	Name    string
	Members map[string]Value
}

func (m *ModulVal) Type() string   { return "Modul" }
func (m *ModulVal) String() string { return fmt.Sprintf("<modul %s>", m.Name) }

// BuiltinFnVal merepresentasikan fungsi bawaan pustaka standar
type BuiltinFnVal struct {
	Name string
	Fn   func(args []Value) (Value, error)
}

func (b *BuiltinFnVal) Type() string   { return "BuiltinFn" }
func (b *BuiltinFnVal) String() string { return fmt.Sprintf("<fungsi_bawaan %s>", b.Name) }

// KesalahanVal merepresentasikan kesalahan runtime atau kegagalan penegasan uji
type KesalahanVal struct {
	Message string
}

func (k *KesalahanVal) Type() string   { return "Kesalahan" }
func (k *KesalahanVal) String() string { return fmt.Sprintf("Kesalahan: %s", k.Message) }

// PetaVal merepresentasikan struktur data kamus/map runtime
type PetaVal struct {
	Entries map[string]Value
}

func (p *PetaVal) Type() string { return "Peta" }
func (p *PetaVal) String() string {
	var parts []string
	for k, v := range p.Entries {
		parts = append(parts, fmt.Sprintf("%q: %s", k, v.String()))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// KelasVal merepresentasikan cetak biru kelas objek di runtime
type KelasVal struct {
	Name        string
	Constructor *ast.ConstructorDecl
	Methods     map[string]*ast.FunctionDecl
	Env         *Environment
}

func (k *KelasVal) Type() string   { return "Kelas" }
func (k *KelasVal) String() string { return fmt.Sprintf("<kelas %s>", k.Name) }

// ObjekVal merepresentasikan instance nyata dari suatu Kelas
type ObjekVal struct {
	Class  *KelasVal
	Fields map[string]Value
}

func (o *ObjekVal) Type() string { return o.Class.Name }
func (o *ObjekVal) String() string {
	var fields []string
	for k, v := range o.Fields {
		fields = append(fields, fmt.Sprintf("%s: %s", k, v.String()))
	}
	return fmt.Sprintf("%s{%s}", o.Class.Name, strings.Join(fields, ", "))
}

var (
	BenarInstance  = &LogikaVal{Val: true}
	SalahInstance  = &LogikaVal{Val: false}
	KosongInstance = &KosongVal{}
)
