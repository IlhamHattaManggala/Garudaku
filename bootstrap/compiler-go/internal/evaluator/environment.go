package evaluator

import "garudaku/bootstrap/internal/ast"

// Environment menyimpan nilai variabel pada lingkungan eksekusi runtime.
type Environment struct {
	store  map[string]Value
	outer  *Environment
	defers []ast.Expression
}

// NewEnvironment membuat lingkungan global baru.
func NewEnvironment() *Environment {
	return &Environment{
		store:  make(map[string]Value),
		outer:  nil,
		defers: nil,
	}
}

// NewEnclosedEnvironment membuat lingkungan lokal baru yang merujuk ke lingkungan induk.
func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

// AddDefer mendaftarkan ekspresi tunda untuk dieksekusi secara LIFO pada akhir cakupan.
func (e *Environment) AddDefer(expr ast.Expression) {
	e.defers = append(e.defers, expr)
}

// PopDefers mengambil seluruh tunda dan mengosongkan antrean cakupan saat ini.
func (e *Environment) PopDefers() []ast.Expression {
	res := e.defers
	e.defers = nil
	return res
}

// Get mencari nilai variabel dari lingkungan lokal atau lingkungan induk.
func (e *Environment) Get(name string) (Value, bool) {
	val, ok := e.store[name]
	if !ok && e.outer != nil {
		return e.outer.Get(name)
	}
	return val, ok
}

// Define mendaftarkan variabel baru dalam lingkungan saat ini.
func (e *Environment) Define(name string, val Value) {
	e.store[name] = val
}

// Set memperbarui nilai variabel yang sudah ada (menelusuri hingga ke lingkup tempat variabel dideklarasikan).
func (e *Environment) Set(name string, val Value) bool {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return true
	}
	if e.outer != nil {
		return e.outer.Set(name, val)
	}
	return false
}

// All mengembalikan salinan semua simbol yang didefinisikan dalam lingkup ini.
func (e *Environment) All() map[string]Value {
	res := make(map[string]Value, len(e.store))
	for k, v := range e.store {
		res[k] = v
	}
	return res
}


