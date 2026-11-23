package types

import "fmt"

// Type adalah antarmuka untuk semua tipe data dalam sistem tipe Garudaku.
type Type interface {
	String() string
	Equals(other Type) bool
	AssignableTo(target Type) bool
}

// BasicKind menentukan jenis tipe dasar.
type BasicKind int

const (
	KindKosong BasicKind = iota
	KindBilangan
	KindDesimal
	KindTeks
	KindKarakter
	KindLogika
	KindBebas // Tipe wildcard/any untuk fungsi bawaan seperti tampilkan(...)
)

// BasicType merepresentasikan tipe data primitif Garudaku.
type BasicType struct {
	Kind BasicKind
	Name string
}

func (b *BasicType) String() string {
	return b.Name
}

func (b *BasicType) Equals(other Type) bool {
	if other == nil {
		return false
	}
	if b.Kind == KindBebas || other == Bebas {
		return true
	}
	if ob, ok := other.(*BasicType); ok {
		return b.Kind == ob.Kind
	}
	return false
}

func (b *BasicType) AssignableTo(target Type) bool {
	if target == nil {
		return false
	}
	if target == Bebas || b.Kind == KindBebas {
		return true
	}
	// Jika target opsional (T?), maka T dapat ditugaskan ke T?
	if opt, ok := target.(*OpsionalType); ok {
		return b.AssignableTo(opt.Inner) || b.Kind == KindKosong
	}
	return b.Equals(target)
}

// Definisi instansi tipe primitif standar
var (
	Kosong   = &BasicType{Kind: KindKosong, Name: "Kosong"}
	Bilangan = &BasicType{Kind: KindBilangan, Name: "Bilangan"}
	Desimal  = &BasicType{Kind: KindDesimal, Name: "Desimal"}
	Teks     = &BasicType{Kind: KindTeks, Name: "Teks"}
	Karakter = &BasicType{Kind: KindKarakter, Name: "Karakter"}
	Logika   = &BasicType{Kind: KindLogika, Name: "Logika"}
	Bebas    = &BasicType{Kind: KindBebas, Name: "Bebas"}
)

// DaftarType merepresentasikan tipe array/daftar homogen: Daftar<T>.
type DaftarType struct {
	Elem Type
}

func (d *DaftarType) String() string {
	return fmt.Sprintf("Daftar<%s>", d.Elem.String())
}

func (d *DaftarType) Equals(other Type) bool {
	if od, ok := other.(*DaftarType); ok {
		return d.Elem.Equals(od.Elem)
	}
	return other == Bebas
}

func (d *DaftarType) AssignableTo(target Type) bool {
	if target == Bebas {
		return true
	}
	if opt, ok := target.(*OpsionalType); ok {
		return d.AssignableTo(opt.Inner)
	}
	if od, ok := target.(*DaftarType); ok {
		return d.Elem.AssignableTo(od.Elem)
	}
	return false
}

// PetaType merepresentasikan struktur dictionary: Peta<K, V>.
type PetaType struct {
	Key   Type
	Value Type
}

func (p *PetaType) String() string {
	return fmt.Sprintf("Peta<%s, %s>", p.Key.String(), p.Value.String())
}

func (p *PetaType) Equals(other Type) bool {
	if op, ok := other.(*PetaType); ok {
		return p.Key.Equals(op.Key) && p.Value.Equals(op.Value)
	}
	return other == Bebas
}

func (p *PetaType) AssignableTo(target Type) bool {
	if target == Bebas {
		return true
	}
	if opt, ok := target.(*OpsionalType); ok {
		return p.AssignableTo(opt.Inner)
	}
	if op, ok := target.(*PetaType); ok {
		return p.Key.AssignableTo(op.Key) && p.Value.AssignableTo(op.Value)
	}
	return false
}

// FungsiType merepresentasikan tipe fungsi dengan daftar parameter dan tipe kembalian.
type FungsiType struct {
	Params     []Type
	ReturnType Type
}

func (f *FungsiType) String() string {
	var pStr string
	for i, p := range f.Params {
		if i > 0 {
			pStr += ", "
		}
		pStr += p.String()
	}
	return fmt.Sprintf("fungsi(%s): %s", pStr, f.ReturnType.String())
}

func (f *FungsiType) Equals(other Type) bool {
	of, ok := other.(*FungsiType)
	if !ok {
		return other == Bebas
	}
	if len(f.Params) != len(of.Params) {
		return false
	}
	for i := range f.Params {
		if !f.Params[i].Equals(of.Params[i]) {
			return false
		}
	}
	return f.ReturnType.Equals(of.ReturnType)
}

func (f *FungsiType) AssignableTo(target Type) bool {
	return f.Equals(target)
}

// OpsionalType merepresentasikan tipe nullable: T? (bisa T atau Kosong).
type OpsionalType struct {
	Inner Type
}

func (o *OpsionalType) String() string {
	return o.Inner.String() + "?"
}

func (o *OpsionalType) Equals(other Type) bool {
	if oo, ok := other.(*OpsionalType); ok {
		return o.Inner.Equals(oo.Inner)
	}
	return other == Bebas
}

func (o *OpsionalType) AssignableTo(target Type) bool {
	if target == Bebas {
		return true
	}
	if ot, ok := target.(*OpsionalType); ok {
		return o.Inner.AssignableTo(ot.Inner)
	}
	return false
}

// FromName memetakan nama string tipe bahasa Indonesia ke Type Garudaku.
func FromName(name string) Type {
	switch name {
	case "Bilangan":
		return Bilangan
	case "Desimal":
		return Desimal
	case "Teks":
		return Teks
	case "Karakter":
		return Karakter
	case "Logika":
		return Logika
	case "Kosong":
		return Kosong
	default:
		return nil
	}
}

